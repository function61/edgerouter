package erserver

import (
	"net/http"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

func TestIncAppCodeMethodCounter(t *testing.T) {
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{
		Name: "test_requests",
		Help: "Test request count.",
	}, []string{"app", "code", "method"})

	type series struct{ app, method string }
	want := map[series]float64{
		{allAppKey, "_OTHER"}:     2,
		{"appNotFound", "_OTHER"}: 2,
	}
	for _, method := range []string{
		http.MethodGet, "PROPFIND", "PROPPATCH", "MKCOL", "COPY", "MOVE", "LOCK", "UNLOCK", "REPORT", "MKCALENDAR",
	} {
		incAppCodeMethodCounter(counter, "appNotFound", "404", method)
		want[series{allAppKey, method}] = 1
		want[series{"appNotFound", method}] = 1
	}
	for _, method := range []string{"CUSTOM", "OTHER"} {
		incAppCodeMethodCounter(counter, "appNotFound", "404", method)
	}

	registry := prometheus.NewRegistry()
	registry.MustRegister(counter)
	families, err := registry.Gather()
	if err != nil {
		t.Fatal(err)
	}
	if len(families) != 1 || len(families[0].GetMetric()) != len(want) {
		t.Fatalf("expected %d counter series in one family, got %v", len(want), families)
	}

	for _, metric := range families[0].GetMetric() {
		key := series{}
		for _, label := range metric.GetLabel() {
			switch label.GetName() {
			case "app":
				key.app = label.GetValue()
			case "method":
				key.method = label.GetValue()
			}
		}
		if got := metric.GetCounter().GetValue(); got != want[key] {
			t.Errorf("counter for %+v = %v, want %v", key, got, want[key])
		}
	}
}
