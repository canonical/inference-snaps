package engines

import "testing"

func TestDriverBranchConstraints(t *testing.T) {
	tests := []struct {
		constraint string
		want       [3]bool
	}{
		{">=580", [3]bool{false, true, true}},
		{">580", [3]bool{false, false, true}},
		{"<580", [3]bool{true, false, false}},
		{"<=580", [3]bool{true, true, false}},
		{"==580", [3]bool{false, true, false}},
	}
	versions := []string{"579.99", "580.95.05", "581.0"}
	for _, tt := range tests {
		t.Run(tt.constraint, func(t *testing.T) {
			if err := ValidateDriverBranchConstraint(tt.constraint); err != nil {
				t.Fatalf("ValidateDriverBranchConstraint(%q): %v", tt.constraint, err)
			}
			for i, version := range versions {
				got, err := DriverBranchMatches(tt.constraint, version)
				if err != nil || got != tt.want[i] {
					t.Errorf("DriverBranchMatches(%q, %q) = %v, %v; want %v", tt.constraint, version, got, err, tt.want[i])
				}
			}
		})
	}
}

func TestInvalidDriverBranchConstraints(t *testing.T) {
	constraints := []string{
		"", "580", ">=", "!=580", "=580", ">=580,<590", ">=580 || <590",
		"580.1", ">= 580", " 580", "580 ", "-580", "+580",
		">=18446744073709551616",
	}
	for _, constraint := range constraints {
		t.Run(constraint, func(t *testing.T) {
			if err := ValidateDriverBranchConstraint(constraint); err == nil {
				t.Errorf("ValidateDriverBranchConstraint(%q) succeeded, want error", constraint)
			}
			if _, err := DriverBranchMatches(constraint, "580.95.05"); err == nil {
				t.Errorf("DriverBranchMatches(%q) succeeded, want error", constraint)
			}
		})
	}
}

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
			matches, err := DriverBranchMatches("==580", tt.driverVersion)
			if err != nil {
				t.Fatalf("DriverBranchMatches(%q) error = %v", tt.driverVersion, err)
			}
			if !matches {
				t.Fatalf("DriverBranchMatches(%q) = false, want true", tt.driverVersion)
			}
		})
	}
}
