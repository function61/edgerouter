package erserver

import (
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/function61/edgerouter/pkg/erconfig"
)

func TestMakeBackendRejectsEmptyAuthV0Token(t *testing.T) {
	config := erconfig.AuthV0Backend("", erconfig.RedirectBackend("/next"))
	handler, err := makeBackendInternal(context.Background(), "app", config, nil, slog.Default())
	if handler != nil || err == nil || !strings.Contains(err.Error(), "BearerToken") {
		t.Fatalf("expected empty token to prevent handler construction, got handler %T, error %v", handler, err)
	}
}
