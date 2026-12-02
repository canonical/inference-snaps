package engines

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	driverBranchTermPattern = regexp.MustCompile(`^(>=|<=|!=|==|>|<|=)?\s*([0-9]+)$`)
	driverVersionPattern    = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)*$`)
)

type driverBranchComparison struct {
	operator string
	branch   uint64
}

// ValidateDriverBranchConstraint checks that each comparison uses a numeric branch.
func ValidateDriverBranchConstraint(constraint string) error {
	_, err := parseDriverBranchConstraint(constraint)
	return err
}

// DriverBranchMatches compares a constraint against the first numeric component of a driver version.
func DriverBranchMatches(constraint, driverVersion string) (bool, error) {
	alternatives, err := parseDriverBranchConstraint(constraint)
	if err != nil {
		return false, fmt.Errorf("parsing constraint %q: %w", constraint, err)
	}

	if !driverVersionPattern.MatchString(driverVersion) {
		return false, fmt.Errorf("parsing NVIDIA driver version %q: invalid numeric components", driverVersion)
	}
	branch, err := strconv.ParseUint(strings.SplitN(driverVersion, ".", 2)[0], 10, 64)
	if err != nil {
		return false, fmt.Errorf("parsing NVIDIA driver version %q: invalid branch: %w", driverVersion, err)
	}

	for _, conjunction := range alternatives {
		matches := true
		for _, comparison := range conjunction {
			switch comparison.operator {
			case ">":
				matches = branch > comparison.branch
			case ">=":
				matches = branch >= comparison.branch
			case "<":
				matches = branch < comparison.branch
			case "<=":
				matches = branch <= comparison.branch
			case "!=":
				matches = branch != comparison.branch
			case "=":
				matches = branch == comparison.branch
			}
			if !matches {
				break
			}
		}
		if matches {
			return true, nil
		}
	}

	return false, nil
}

func parseDriverBranchConstraint(constraint string) ([][]driverBranchComparison, error) {
	var alternatives [][]driverBranchComparison
	for _, disjunction := range strings.Split(constraint, "||") {
		disjunction = strings.TrimSpace(disjunction)
		if disjunction == "" {
			return nil, fmt.Errorf("constraint must use branch-only numbers (for example, >=580)")
		}

		var conjunction []driverBranchComparison
		for _, term := range strings.Split(disjunction, ",") {
			parts := driverBranchTermPattern.FindStringSubmatch(strings.TrimSpace(term))
			if parts == nil {
				return nil, fmt.Errorf("constraint must use branch-only numbers (for example, >=580)")
			}
			branch, err := strconv.ParseUint(parts[2], 10, 64)
			if err != nil {
				return nil, fmt.Errorf("invalid branch %q: %w", parts[2], err)
			}
			operator := parts[1]
			if operator == "" || operator == "==" {
				operator = "="
			}
			conjunction = append(conjunction, driverBranchComparison{
				operator: operator,
				branch:   branch,
			})
		}
		alternatives = append(alternatives, conjunction)
	}
	return alternatives, nil
}
