// Command evalhelper backs the Docker-based fixture hooks with 2 small,
// dependency-free utilities that run as containers on the internal fixture
// network (see evals/custom/fixtures/README.md):
//
//	evalhelper serve
//	    Stub downstream HTTP server: answers every GET with 200 and a small
//	    synthetic JSON body. Listens on PORT (default 9090).
//
//	evalhelper probe <url> [count]
//	    Traffic driver: performs count (default 3) successful GET requests
//	    against url, retrying until the target is ready or PROBE_TIMEOUT
//	    (default 60s) elapses. Reads every response body to the end.
//	    Exits non-zero when the requests cannot be
//	    completed, failing the scenario's Run hook.
//	    PROBE_TRACEPARENT optionally supplies an incoming W3C traceparent.
//
// All data served is obviously synthetic (TEST-SKU-0001 style).
package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("evalhelper: usage: evalhelper serve | evalhelper probe <url> [count]")
	}
	switch os.Args[1] {
	case "serve":
		serve()
	case "probe":
		if len(os.Args) < 3 {
			log.Fatal("evalhelper: usage: evalhelper probe <url> [count]")
		}
		count := 3
		if len(os.Args) >= 4 {
			n, err := strconv.Atoi(os.Args[3])
			if err != nil || n < 1 {
				log.Fatalf("evalhelper: invalid probe count %q", os.Args[3])
			}
			count = n
		}
		if err := probe(os.Args[2], count); err != nil {
			log.Fatalf("evalhelper: %v", err)
		}
	default:
		log.Fatalf("evalhelper: unknown mode %q", os.Args[1])
	}
}

// serve runs the stub downstream server the fixtures call via DOWNSTREAM_URL.
func serve() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "9090"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, `{"error":"method not allowed"}`, http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"sku":"TEST-SKU-0001","stock":7}`)
	})
	log.Printf("evalhelper: stub downstream listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("evalhelper: serve: %v", err)
	}
}

// probe drives traffic at a fixture endpoint, retrying while it starts up.
func probe(url string, count int) error {
	timeout := 60 * time.Second
	if v := os.Getenv("PROBE_TIMEOUT"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil {
			return fmt.Errorf("invalid PROBE_TIMEOUT %q: %w", v, err)
		}
		timeout = d
	}
	client := &http.Client{Timeout: 10 * time.Second}
	deadline := time.Now().Add(timeout)

	succeeded := 0
	var lastErr error
	for succeeded < count {
		if time.Now().After(deadline) {
			return fmt.Errorf("probe %s: %d/%d requests succeeded before the %s deadline (last error: %v)", url, succeeded, count, timeout, lastErr)
		}
		req, err := http.NewRequest(http.MethodGet, url, nil)
		if err != nil {
			return err
		}
		if parent := os.Getenv("PROBE_TRACEPARENT"); parent != "" {
			req.Header.Set("traceparent", parent)
		}
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			time.Sleep(500 * time.Millisecond)
			continue
		}
		// Read the body to the end before closing it, like a real client.
		// Closing it unread drops the connection while the server may still
		// be finishing the response: Next.js 16.4.4 and later then never end
		// the request's root SERVER span, so it is never exported.
		_, err = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			lastErr = fmt.Errorf("read response body: %w", err)
			time.Sleep(500 * time.Millisecond)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("status %d", resp.StatusCode)
			time.Sleep(500 * time.Millisecond)
			continue
		}
		succeeded++
	}
	log.Printf("evalhelper: probe %s: %d requests succeeded", url, succeeded)
	return nil
}
