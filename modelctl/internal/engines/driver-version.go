package engines

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	driverBranchTermPattern = regexp.MustCompile(`^(>=|<=|==|>|<)([0-9]+)$`)
	driverVersionPattern    = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*$`)
)

type driverBranchComparison struct {
	operator string
	branch   uint64
}

// ValidateDriverBranchConstraint checks that the constraint is a single numeric branch comparison.
func ValidateDriverBranchConstraint(constraint string) error {
	_, err := parseDriverBranchConstraint(constraint)
	return err
}

// DriverBranchMatches compares a constraint against the first numeric component of a driver version.
func DriverBranchMatches(constraint, driverVersion string) (bool, error) {
	comparison, err := parseDriverBranchConstraint(constraint)
	if err != nil {
		return false, fmt.Errorf("parsing constraint %q: %w", constraint, err)
	}

	if !driverVersionPattern.MatchString(driverVersion) {
		return false, fmt.Errorf("parsing driver version %q: invalid numeric components", driverVersion)
	}
	branch, err := strconv.ParseUint(strings.SplitN(driverVersion, ".", 2)[0], 10, 64)
	if err != nil {
		return false, fmt.Errorf("parsing driver version %q: invalid branch: %w", driverVersion, err)
	}

	switch comparison.operator {
	case ">":
		return branch > comparison.branch, nil
	case ">=":
		return branch >= comparison.branch, nil
	case "<":
		return branch < comparison.branch, nil
	case "<=":
		return branch <= comparison.branch, nil
	case "==":
		return branch == comparison.branch, nil
	}
	return false, fmt.Errorf("unsupported driver branch operator %q", comparison.operator)
}

func parseDriverBranchConstraint(constraint string) (driverBranchComparison, error) {
	parts := driverBranchTermPattern.FindStringSubmatch(constraint)
	if parts == nil {
		return driverBranchComparison{}, fmt.Errorf("constraint must use a single branch-only comparison with an operator (for example, >=580)")
	}
	branch, err := strconv.ParseUint(parts[2], 10, 64)
	if err != nil {
		return driverBranchComparison{}, fmt.Errorf("invalid branch %q: %w", parts[2], err)
	}
	return driverBranchComparison{operator: parts[1], branch: branch}, nil
}
