package engine

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"github.com/metatube-community/metatube-sdk-go/collection/maps"
	"github.com/metatube-community/metatube-sdk-go/engine/providerid"
	"github.com/metatube-community/metatube-sdk-go/model"
	mt "github.com/metatube-community/metatube-sdk-go/provider"
)

type sampleMovie struct {
	mt.MovieProvider
	name, number string
	delay        time.Duration
	err          error
	priority     float64
}

func (p sampleMovie) Name() string                          { return p.name }
func (p sampleMovie) Priority() float64                     { return p.priority }
func (p sampleMovie) NormalizeMovieKeyword(q string) string { return q }
func (p sampleMovie) SearchMovie(q string) ([]*model.MovieSearchResult, error) {
	time.Sleep(p.delay)
	if p.number == "" {
		return nil, p.err
	}
	return []*model.MovieSearchResult{{Provider: p.name, Number: p.number, ID: q, Title: "sample", Homepage: "https://example.org"}}, nil
}
func sampleEngine(ps ...sampleMovie) *Engine {
	e := &Engine{movieProviders: maps.NewCaseInsensitiveMap[mt.MovieProvider]()}
	for _, p := range ps {
		e.movieProviders.Set(p.name, p)
	}
	return e
}

func TestMovieBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		slow := sampleMovie{name: "slow", number: "EX-123", delay: 20 * time.Second, priority: 1}
		e := sampleEngine(slow, sampleMovie{name: "fast", number: "EX-124", priority: 100})
		start := time.Now()
		rows, err := e.SearchMovieAll("EX-123", false)
		if err != nil || len(rows) != 1 || time.Since(start) != 12*time.Second || e.MovieSearchStats()["slow"].Timeout != 1 {
			t.Fatal(rows, err, e.MovieSearchStats())
		}
		rows, err = e.SearchMovieAllContext(context.Background(), "EX-123", false, true)
		if err != nil || len(rows) != 2 || rows[0].Number != "EX-123" || e.MovieSearchStats()["slow"].InFlight != 0 {
			t.Fatal(rows, err)
		}
		e = sampleEngine(slow)
		_, err = e.SearchMovieAll("EX-123", false)
		if err == nil || err.Error() != "Gateway Timeout" {
			t.Fatal(err)
		}
		time.Sleep(9 * time.Second)
		if e.MovieSearchStats()["slow"].InFlight != 0 {
			t.Fatal(e.MovieSearchStats())
		}
	})
}

func TestMovieHealth(t *testing.T) {
	e := sampleEngine(sampleMovie{name: "down", err: errors.New("offline")}, sampleMovie{name: "empty"}, sampleMovie{name: "skip", err: mt.ErrInvalidID})
	for range 4 {
		_, err := e.SearchMovieAll("EX-123", false)
		if err == nil || err.Error() != "Bad Gateway" {
			t.Fatal(err)
		}
	}
	s := e.MovieSearchStats()
	if s["down"].Failed != 3 || s["down"].Skipped != 1 || s["empty"].Empty != 4 || s["skip"].Inapplicable != 4 {
		t.Fatal(s)
	}
	e.movieProviders.Set("down", sampleMovie{name: "down"})
	_, err := e.SearchMovieAllContext(context.Background(), "EX-123", false, true)
	if !errors.Is(err, mt.ErrInfoNotFound) || !e.MovieSearchStats()["down"].CooldownUntil.IsZero() {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err = e.SearchMovieAllContext(ctx, "EX-123", false, false); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestMovieRetired(t *testing.T) {
	e := Default()
	if !e.IsMovieProvider("AVBASE") || e.IsMovieProvider("SOD") || e.IsMovieProvider("FC2PPVDB") {
		t.Fatal("registration")
	}
	m := model.MovieInfo{Provider: "SOD", ID: "old", Number: "EX-123", Title: "example", Homepage: "https://example.org", CoverURL: "https://example.org/test"}
	if err := e.db.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	pid := providerid.ProviderID{Provider: "sod", ID: "old"}
	if info, err := e.GetMovieInfoByProviderID(pid, true); err != nil || info.ID != "old" {
		t.Fatal(err)
	}
	if _, err := e.GetMovieInfoByProviderID(pid, false); !errors.Is(err, mt.ErrProviderNotFound) {
		t.Fatal(err)
	}
	pid.ID = "other"
	if _, err := e.GetMovieInfoByProviderID(pid, true); !errors.Is(err, mt.ErrProviderNotFound) {
		t.Fatal(err)
	}
}

func TestMovieFallback(t *testing.T) {
	e := Default()
	e.movieProviders = sampleEngine(sampleMovie{name: "test", err: errors.New("offline")}).movieProviders
	m := model.MovieInfo{Provider: "test", ID: "cached", Number: "EX-123", Title: "example", Homepage: "https://example.org", CoverURL: "https://example.org/test"}
	if err := e.db.Create(&m).Error; err != nil {
		t.Fatal(err)
	}
	rows, err := e.SearchMovieAll("EX-123", true)
	if err != nil || len(rows) != 1 || rows[0].ID != "cached" || e.MovieSearchStats()["test"].Failed != 1 {
		t.Fatal(err, rows)
	}
}

func TestMovieCooldownAndLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var h movieHealth
		for range 4 {
			if !h.begin("sample", false) {
				t.Fatal("early limit")
			}
		}
		if h.begin("sample", true) {
			t.Fatal("full bypassed worker cap")
		}
		for range 4 {
			h.release("sample")
		}
		for range 3 {
			h.record("sample", time.Second, false, context.DeadlineExceeded)
		}
		if h.begin("sample", false) {
			t.Fatal("cooldown missing")
		}
		time.Sleep(time.Minute)
		if !h.begin("sample", false) {
			t.Fatal("cooldown did not expire")
		}
		h.release("sample")
	})
}

func TestSDDMAutomaticGuard(t *testing.T) {
	e := sampleEngine(sampleMovie{name: "unrelated", number: "SDDM-552-AI", priority: 100}, sampleMovie{name: "other", number: "PYM-444", priority: 100})
	if rows, err := e.SearchMovieAll("SDDM-174.mp4", false); !errors.Is(err, mt.ErrInfoNotFound) || len(rows) != 0 {
		t.Fatal(rows, err)
	}
	if rows, err := e.SearchMovieAllContext(context.Background(), "SDDM-174", false, true); err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	e.movieProviders.Set("disc", sampleMovie{name: "disc", number: "SDDM-174", priority: 1})
	if rows, err := e.SearchMovieAll("sddm-174", false); err != nil || len(rows) != 1 || rows[0].Provider != "disc" {
		t.Fatal(rows, err)
	}
}
