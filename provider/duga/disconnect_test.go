package duga

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/metatube-community/metatube-sdk-go/provider/internal/scraper"
)

type searchTransport func(*http.Request) (*http.Response, error)

func (f searchTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestSearchDisconnect(t *testing.T) {
	for _, tc := range []struct {
		name          string
		first         error
		status, calls int
		fails         bool
	}{
		{"recovered", io.EOF, 200, 2, false},
		{"persistent", io.ErrUnexpectedEOF, 0, 2, true},
		{"unavailable", nil, 503, 1, true},
		{"empty", nil, 200, 1, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			d := New()
			scraper.WithTransport(searchTransport(func(r *http.Request) (*http.Response, error) {
				calls++
				if calls == 1 && tc.first != nil || tc.status == 0 {
					return nil, tc.first
				}
				return &http.Response{StatusCode: tc.status, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("<html></html>")), Request: r}, nil
			}))(d.Scraper)
			_, err := d.SearchMovie("sample")
			if calls != tc.calls || (err != nil) != tc.fails {
				t.Fatalf("calls=%d error=%v", calls, err)
			}
		})
	}
}
