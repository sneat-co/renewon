// Command renewond is the RenewOn backend dev/E2E server. Production wires the
// renewon module into the shared sneat-go server instead (see PLAN.md).
package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v0/api4renewon/about", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("renewond ok"))
	})
	addr := ":" + envOr("PORT", "8080")
	log.Printf("renewond listening on %s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
