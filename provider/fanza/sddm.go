package fanza

import (
	"regexp"
	"sort"
	"strings"

	"github.com/metatube-community/metatube-sdk-go/model"
)

var (
	sdDisc    = regexp.MustCompile(`^1sd[0-9]{3,4}(dod)?$`)
	sddmSKU   = regexp.MustCompile(`^1sddm[0-9]{3,4}(dod)?$`)
	sddmQuery = regexp.MustCompile(`(?i)^sddm[-_]?[0-9]{3,4}$`)
)

// A mono DVD's URL CID can differ from its printed SKU. Use the SKU
// for display but keep the actual detail link's CID for future reads.
func bindDisc(cid string, info *model.MovieInfo) bool {
	if info == nil || !sdDisc.MatchString(cid) || !sddmSKU.MatchString(info.ID) ||
		strings.HasSuffix(cid, "dod") != strings.HasSuffix(info.ID, "dod") ||
		info.Number != ParseNumber(info.ID) {
		return false
	}
	info.ID = cid
	return true
}

// Verify only candidate disc URLs published by FANZA. Never derive the
// SKU from a numeric offset or the package image filename.
func (fz *FANZA) resolveDiscs(rows []*model.MovieSearchResult, sku string) (*model.MovieInfo, error) {
	var last error
	budget := 4
	for _, r := range rows {
		if !sdDisc.MatchString(r.ID) || !strings.HasPrefix(r.Homepage, baseMonoURL) {
			continue
		}
		if sku != "" && strings.HasSuffix(sku, "dod") != strings.HasSuffix(r.ID, "dod") {
			continue
		}
		if cid, err := fz.ParseMovieIDFromURL(r.Homepage); err != nil || cid != r.ID {
			continue
		}
		if budget == 0 {
			break
		}
		budget--
		m, err := fz.getMonoMovieInfoByURL(r.Homepage)
		if err != nil {
			last = err
			continue
		}
		if m == nil || !m.IsValid() || (sku != "" && sku != m.ID) {
			continue
		}
		if bindDisc(r.ID, m) {
			if sku != "" {
				return m, nil
			}
			r.Number = m.Number
		}
	}
	return nil, last
}

func (fz *FANZA) SearchMovie(keyword string) ([]*model.MovieSearchResult, error) {
	rows, err := fz.searchRaw(keyword)
	if err != nil || !sddmQuery.MatchString(keyword) {
		return rows, err
	}
	_, detailErr := fz.resolveDiscs(rows, "")
	want := ParseNumber(strings.NewReplacer("-", "", "_", "").Replace(keyword))
	exact := rows[:0]
	for _, r := range rows {
		if strings.EqualFold(r.Number, want) {
			exact = append(exact, r)
		}
	}
	if len(exact) == 0 && detailErr != nil {
		return nil, detailErr
	}
	sort.SliceStable(exact, func(i, j int) bool { return originalFirst(exact[i].ID, exact[j].ID) })
	return exact, nil
}

// Support previous plugin bindings that stored the printed SKU.
func (fz *FANZA) restoreDisc(sku string) (*model.MovieInfo, error) {
	rows, err := fz.searchMovieNext(strings.TrimSuffix(sku[1:], "dod"))
	if err != nil {
		return nil, err
	}
	for _, r := range rows {
		if r.ID == sku {
			return nil, nil
		}
	}
	return fz.resolveDiscs(rows, sku)
}

// Keep both releases while preferring the original over DOD for auto-selection.
func originalFirst(a, b string) bool {
	return !strings.HasSuffix(a, "dod") && strings.HasSuffix(b, "dod")
}
