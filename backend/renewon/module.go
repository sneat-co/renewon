package renewon

import (
	"github.com/sneat-co/renewon/backend/renewon/api4renewon"
	"github.com/sneat-co/renewon/backend/renewon/const4renewon"
	"github.com/sneat-co/sneat-go-core/module"
)

// Module is the RenewOn extension module, registered into the shared sneat-go
// server in production (see PLAN.md, step 6).
func Module() module.Module {
	return module.NewModule(const4renewon.ModuleID, module.RegisterRoutes(api4renewon.RegisterHttpRoutes))
}
