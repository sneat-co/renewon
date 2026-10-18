package renewon

import (
	"testing"

	"github.com/sneat-co/renewon/backend/renewon/const4renewon"
)

func TestExtension(t *testing.T) {
	ext := Extension()
	if ext.ID() != const4renewon.ModuleID {
		t.Errorf("expected module ID %s, got %s", const4renewon.ModuleID, ext.ID())
	}
}
