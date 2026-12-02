package engines

import "testing"

func TestDriverBranchMatchesVersionComponentCounts(t *testing.T) {
	tests := []struct {
		name          string
		driverVersion string
	}{
		{"one component", "580"},
		{"two components", "580.159"},
		{"three components", "580.159.03"},
		{"four components", "580.159.03.1"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches, err := DriverBranchMatches("=580", tt.driverVersion)
			if err != nil {
				t.Fatalf("DriverBranchMatches(%q) error = %v", tt.driverVersion, err)
			}
			if !matches {
				t.Fatalf("DriverBranchMatches(%q) = false, want true", tt.driverVersion)
			}
		})
	}
}
