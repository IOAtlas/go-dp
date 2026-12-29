package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithHeader(t *testing.T) {
	hello := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "hello") })
	handler := WithHeader("X-App", "catalog", WithHeader("X-Version", "v1", hello))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Header().Get("X-App") != "catalog" || w.Header().Get("X-Version") != "v1" || w.Body.String() != "hello" {
		t.Fatal(w)
	}
}
