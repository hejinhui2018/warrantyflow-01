package api

import (
	"github.com/hejinhui2018/warrantyflow-01/claims"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	a := App{Claims: claims.NewRepository()}
	w := httptest.NewRecorder()
	a.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/health", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
}
