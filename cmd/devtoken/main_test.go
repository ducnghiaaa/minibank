package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func status(h http.Handler, path string) int {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))
	return w.Code
}

// In the cluster it only stands in for security: it must not hand out login tokens.
func TestTxnOnlyServesNoLoginTokens(t *testing.T) {
	local, cluster := newMux("http://x", false), newMux("http://x", true)
	for _, path := range []string{"/token?sub=u1", "/.well-known/jwks.json"} {
		if got := status(local, path); got != http.StatusOK {
			t.Errorf("local %s = %d, want 200", path, got)
		}
		if got := status(cluster, path); got != http.StatusNotFound {
			t.Errorf("cluster %s = %d, want 404", path, got)
		}
	}
	for _, path := range []string{"/txn-token?sub=u1&to=1&amount=5&key=k", "/security/.well-known/jwks.json"} {
		if got := status(cluster, path); got != http.StatusOK {
			t.Errorf("cluster %s = %d, want 200", path, got)
		}
	}
}
