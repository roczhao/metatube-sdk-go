package engine

import (
	"context"
	"errors"
	"net"
	"net/http"
	"sync"
	"time"

	api "github.com/metatube-community/metatube-sdk-go/errors"
	"github.com/metatube-community/metatube-sdk-go/model"
	mt "github.com/metatube-community/metatube-sdk-go/provider"
)

// MovieStats covers aggregate movie searches, before database fallback.
type MovieStats struct {
	Hits, Empty, Failed, Timeout, Inapplicable, Skipped uint64
	InFlight                                            int
	LastMillis                                          int64
	CooldownUntil                                       time.Time
	streak                                              int
}

type movieHealth struct {
	sync.Mutex
	byName map[string]*MovieStats
}

func (e *Engine) MovieSearchStats() map[string]MovieStats {
	h := &e.searchHealth
	h.Lock()
	defer h.Unlock()
	out := make(map[string]MovieStats)
	for name, s := range h.byName {
		out[name] = *s
	}
	return out
}

func (h *movieHealth) begin(name string, full bool) bool {
	h.Lock()
	defer h.Unlock()
	if h.byName == nil {
		h.byName = make(map[string]*MovieStats)
	}
	if h.byName[name] == nil {
		h.byName[name] = new(MovieStats)
	}
	s := h.byName[name]
	if s.InFlight >= 4 || (!full && time.Now().Before(s.CooldownUntil)) {
		s.Skipped++
		return false
	}
	s.InFlight++
	return true
}

func (h *movieHealth) release(name string) {
	h.Lock()
	h.byName[name].InFlight--
	h.Unlock()
}

func (h *movieHealth) record(name string, elapsed time.Duration, hit bool, err error) (failed bool) {
	h.Lock()
	defer h.Unlock()
	s := h.byName[name]
	s.LastMillis = elapsed.Milliseconds()
	var ne net.Error
	var status interface{ StatusCode() int }
	switch {
	case errors.Is(err, mt.ErrInvalidKeyword), errors.Is(err, mt.ErrInvalidID):
		s.Inapplicable++
		return false
	case err == nil && hit:
		s.Hits++
	case err == nil, errors.Is(err, mt.ErrInfoNotFound), errors.As(err, &status) && status.StatusCode() == 404:
		s.Empty++
	default:
		if errors.As(err, &ne) && ne.Timeout() {
			s.Timeout++
		} else {
			s.Failed++
		}
		s.streak++
		if s.streak >= 3 {
			s.CooldownUntil = time.Now().Add(time.Minute)
			s.streak = 0
		}
		return true
	}
	s.streak = 0
	s.CooldownUntil = time.Time{}
	return false
}

func (e *Engine) searchMovieAll(ctx context.Context, keyword string, full bool) (results []*model.MovieSearchResult, err error) {
	if err = ctx.Err(); err != nil {
		return
	}
	type response struct {
		name    string
		rows    []*model.MovieSearchResult
		err     error
		elapsed time.Duration
	}
	// Providers do not accept contexts. Keep one slot per worker for late replies,
	// and retain the concurrency charge until the underlying request really ends.
	replies := make(chan response, e.movieProviders.Len())
	pending := make(map[string]bool)
	var deadline <-chan time.Time
	if !full {
		timer := time.NewTimer(12 * time.Second)
		defer timer.Stop()
		deadline = timer.C
	}
	failed := false
	start := time.Now()
	h := &e.searchHealth
	for _, p := range e.movieProviders.Iterator() {
		name := p.Name()
		if !h.begin(name, full) {
			failed = true
			continue
		}
		pending[name] = true
		go func() {
			rows, err := e.searchMovie(keyword, p, false)
			h.release(name)
			replies <- response{name, rows, err, time.Since(start)}
		}()
	}
	for len(pending) > 0 {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-deadline:
			for name := range pending {
				h.record(name, time.Since(start), false, context.DeadlineExceeded)
			}
			if len(results) == 0 {
				return nil, api.FromCode(http.StatusGatewayTimeout)
			}
			return results, nil
		case r := <-replies:
			delete(pending, r.name)
			before := len(results)
			if r.err == nil {
				for _, row := range r.rows {
					if row != nil && row.IsValid() && e.IsMovieProvider(row.Provider) {
						results = append(results, row)
					}
				}
				if len(r.rows) > 0 && len(results) == before {
					r.err = mt.ErrIncompleteMetadata
				}
			}
			if h.record(r.name, r.elapsed, len(results) > before, r.err) {
				failed = true
			}
		}
	}
	if len(results) == 0 && failed {
		return nil, api.FromCode(http.StatusBadGateway)
	}
	return results, nil
}
