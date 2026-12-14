package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestProbeTraceparent(t *testing.T) {
	for _, parent := range []string{"", "00-11111111111111111111111111111111-2222222222222222-01", "00-33333333333333333333333333333333-4444444444444444-00"} {
		t.Run(parent, func(t *testing.T) {
			t.Setenv("PROBE_TRACEPARENT", parent)
			got := make(chan string, 1)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				got <- r.Header.Get("traceparent")
				w.WriteHeader(http.StatusOK)
			}))
			defer server.Close()
			require.NoError(t, probe(server.URL, 1))
			require.Equal(t, parent, <-got)
		})
	}
}

// TestProbeReadsBodies checks that the probe reads each response body to the
// end: only then does the client reuse the connection, so 3 requests arrive
// over 1 connection instead of dropping a connection per request.
func TestProbeReadsBodies(t *testing.T) {
	var conns atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"order_id":"TEST-0001"}`))
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			conns.Add(1)
		}
	}
	server.Start()
	defer server.Close()
	require.NoError(t, probe(server.URL, 3))
	require.Equal(t, int32(1), conns.Load())
}
