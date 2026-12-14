package route

import (
	"net/http/httptest"
	"testing"

	"github.com/metatube-community/metatube-sdk-go/engine"
	"github.com/metatube-community/metatube-sdk-go/route/auth"
)

func TestMovieStatsAuth(t *testing.T) {
	r := New(engine.Default(), auth.Token("test"))
	for token, want := range map[string]int{"": 401, "Bearer test": 200} {
		req := httptest.NewRequest("GET", "/v1/providers/stats", nil)
		req.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
}
