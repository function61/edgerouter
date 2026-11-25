package turbocharger

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"
)

func TestInvalidAdvertisementDetachesAndAllowsRediscovery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		subtree := turbochargeSubtree{Prefix: "/static"}
		advertisement := subtree.Prefix // The origin no longer includes a manifest ID.
		origin := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(turbochargerAdvertisementHeaderKey, advertisement)
			w.WriteHeader(http.StatusOK)
		})
		middleware := NewMiddleware(origin, nil, slog.New(slog.DiscardHandler))
		expired := make(chan time.Time)
		close(expired)
		middleware.discovered.Store(&discoveredSubtree{
			subtreeVersion:     subtree,
			validUntil:         expired,
			pingURL:            "https://example.com/static",
			originTurbocharged: http.NotFoundHandler(),
		})

		middleware.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/static/file", nil))
		synctest.Wait()
		if got, _ := middleware.discovered.Load().(*discoveredSubtree); got != nil {
			t.Fatal("invalid refresh should detach Turbocharger")
		}

		advertisement = subtree.HeaderValue()
		response := httptest.NewRecorder()
		middleware.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/static/file", nil))
		if response.Code != http.StatusOK {
			t.Fatalf("fallback response status = %d, want %d", response.Code, http.StatusOK)
		}
		if got, _ := middleware.discovered.Load().(*discoveredSubtree); got == nil || !got.subtreeVersion.Equal(subtree) {
			t.Fatal("valid origin advertisement should reattach Turbocharger")
		}
	})
}
