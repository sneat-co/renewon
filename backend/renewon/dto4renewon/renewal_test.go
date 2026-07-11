package dto4renewon

import "testing"

func TestRenewalDbo_Validate(t *testing.T) {
	valid := RenewalDbo{Title: "Car insurance", RenewalDate: "2026-09-01", Status: StatusActive}
	if err := valid.Validate(); err != nil {
		t.Fatalf("expected valid, got %v", err)
	}
	bad := map[string]RenewalDbo{
		"missing title":       {RenewalDate: "2026-09-01", Status: StatusActive},
		"missing renewalDate": {Title: "X", Status: StatusActive},
		"bad status":          {Title: "X", RenewalDate: "2026-09-01", Status: "weird"},
		"amount no currency":  {Title: "X", RenewalDate: "2026-09-01", Status: StatusActive, Amount: &Amount{Value: 10}},
	}
	for name, dbo := range bad {
		t.Run(name, func(t *testing.T) {
			if err := dbo.Validate(); err == nil {
				t.Fatalf("expected error for %q", name)
			}
		})
	}
}
