package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRoutesTanpaSesi(t *testing.T) {
	h := (&Handler{}).Routes() // panic bila ada pola route yang bentrok
	for _, tc := range []struct {
		method, path, site string
		want               int
	}{
		{"GET", "/api/users", "same-origin", http.StatusUnauthorized},
		{"POST", "/api/roles", "same-origin", http.StatusUnauthorized},
		{"GET", "/api/tidak-ada", "same-origin", http.StatusNotFound},
		{"POST", "/api/logout", "cross-site", http.StatusForbidden},
	} {
		req := httptest.NewRequest(tc.method, tc.path, nil)
		req.Header.Set("Sec-Fetch-Site", tc.site)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != tc.want {
			t.Errorf("%s %s = %d, seharusnya %d", tc.method, tc.path, rec.Code, tc.want)
		}
	}
}
