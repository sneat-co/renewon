package api4renewon

import (
	"net/http"

	"github.com/sneat-co/sneat-go-core/extension"
)

// RegisterHttpRoutes registers the RenewOn HTTP surface. Only the health probe
// exists so far; renewals create/update/delete land in the next increments
// (see PLAN.md). Reads are served client-side from Firestore, not here.
func RegisterHttpRoutes(handle extension.HTTPHandleFunc) {
	handle("POST", "/api4renewon/about", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("api4renewon"))
	})
}
