// Command renewond is the RenewOn backend dev/E2E server. It assembles the
// renewon Handler with DEV adapters (in-memory dalgo store, a fixed dev user,
// allow-all space access) so the write endpoints work without real auth locally.
// Production wires the renewon module into the shared sneat-go server with the
// real Firebase-token identity + space-membership adapters (see PLAN.md).
package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"github.com/dal-go/dalgo/adapters/dalgo2memory"
	"github.com/sneat-co/renewon/backend/renewon"
)

// devIdentity treats every request as a fixed dev user (no real auth locally).
type devIdentity struct{}

func (devIdentity) UserID(context.Context, string) (string, bool) { return "dev-user", true }

// devAccess treats the dev user as a member of every space.
type devAccess struct{}

func (devAccess) IsMember(context.Context, string, string) (bool, error) { return true, nil }

var startServer = func(addr string, handler http.Handler) error {
	return http.ListenAndServe(addr, handler)
}

func newServer() (*http.ServeMux, string) {
	// dalgo2memory.New(FirestoreProfile()) rather than
	// sneatcoretesting.NewInMemoryTestDB(): sneatcoretesting is test-only
	// infrastructure and must not be imported by this dev/E2E server binary's
	// production dependency graph. FirestoreProfile still names the real
	// backend this in-memory store stands in for, matching the fleet's other
	// call sites.
	store := renewon.NewDalgoStore(dalgo2memory.New(dalgo2memory.FirestoreProfile()))
	svc := renewon.NewService(store, devAccess{})
	handler := renewon.NewHandler(svc, devIdentity{})

	mux := http.NewServeMux()
	handler.Register(mux)
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("ok"))
	})

	addr := ":" + envOr("PORT", "8080")
	return mux, addr
}

func run() error {
	mux, addr := newServer()
	log.Printf("renewond listening on %s (store=memory, DEV identity)", addr)
	return startServer(addr, mux)
}

var logFatal = log.Fatal

func main() {
	if err := run(); err != nil {
		logFatal(err)
	}
}

func envOr(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
