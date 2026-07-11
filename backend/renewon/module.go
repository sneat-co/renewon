package renewon

import (
	"github.com/sneat-co/renewon/backend/renewon/api4renewon"
	"github.com/sneat-co/renewon/backend/renewon/const4renewon"
	"github.com/sneat-co/sneat-go-core/extension"
)

// Extension returns the RenewOn extension config. In production sneat-go composes
// this with the Firebase-token identity adapter and registers it (see PLAN.md,
// step 6); the standalone cmd/renewond dev server can use it directly.
func Extension() extension.Config {
	return extension.NewExtension(const4renewon.ModuleID,
		extension.RegisterRoutes(api4renewon.RegisterHttpRoutes),
	)
}
