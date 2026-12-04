package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestMetricsRoute(t *testing.T) {
	mux := runtime.NewServeMux(runtime.WithMiddlewares(RecordRoute))
	err := mux.HandlePath(http.MethodGet, "/test/{id}", func(w http.ResponseWriter, _ *http.Request, _ map[string]string) {
		w.WriteHeader(http.StatusTeapot)
	})
	if err != nil {
		t.Fatal(err)
	}
	handler := Metrics(mux)

	httpRequestsTotal.Reset()
	for _, req := range [][2]string{
		{"GET", "/test/1"}, {"GET", "/test/2"}, // разные id, один ряд
		{"GET", "/nope/1"}, {"GET", "/nope/2"},
		{"EVIL1", "/nope"}, {"EVIL2", "/nope"},
	} {
		handler.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(req[0], req[1], nil))
	}

	if n := testutil.CollectAndCount(httpRequestsTotal); n != 3 {
		t.Errorf("got %d series, want 3", n)
	}
	if got := testutil.ToFloat64(httpRequestsTotal.WithLabelValues("GET", "/test/{id=*}", "418")); got != 2 {
		t.Errorf("route counted %v times, want 2", got)
	}
}
