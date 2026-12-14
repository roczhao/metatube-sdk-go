package fanza

import (
	"testing"

	"github.com/metatube-community/metatube-sdk-go/model"
)

func TestSDDMDiscIdentity(t *testing.T) {
	for _, tc := range []struct {
		cid, sku, number string
		valid            bool
	}{
		{"1sd133", "1sddm174", "SDDM-174", true},
		{"1sd133dod", "1sddm174dod", "SDDM-174", true},
		{"1sd133dod", "1sddm174", "SDDM-174", false},
		{"1sd133", "1sddm174dod", "SDDM-174", false},
		{"1sd133", "1sddm174", "SDDM-179", false},
		{"1sd133", "1sd133", "SD-133", false},
		{"isd133", "1sddm174", "SDDM-174", false},
	} {
		m := &model.MovieInfo{ID: tc.sku, Number: tc.number}
		ok := bindDisc(tc.cid, m)
		if ok != tc.valid || ok && m.ID != tc.cid || !ok && m.ID != tc.sku || m.Number != tc.number {
			t.Errorf("%+v: %v %s %s", tc, ok, m.ID, m.Number)
		}
	}
}

func TestSDDMOriginalFirst(t *testing.T) {
	if !originalFirst("1sd015", "1sd015dod") || originalFirst("1sd015dod", "1sd015") || originalFirst("1sd015", "1sd015") {
		t.Fatal("unexpected disc priority")
	}
}
