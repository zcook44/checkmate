package tailoring

import "strings"

// IsAdminDecision reports whether a checklist status and comment are an
// administrator decision rather than an untouched scanner result.
// Plain passes and not-reviewed placeholders from docket are not decisions.
// A non-empty comment that does not match those generated texts is a decision,
// including a manual status change made in checkmate.
func IsAdminDecision(status, comment string) bool {
	switch status {
	case "open", "not_a_finding", "not_applicable", "not_reviewed":
	default:
		return false
	}
	c := strings.TrimSpace(comment)
	if c == "" || isAutomatedComment(c) {
		return false
	}
	return true
}

func isAutomatedComment(c string) bool {
	switch c {
	case "Not a Finding", "Open", "Not Applicable", "NOT REVIEWED":
		return true
	}
	markers := []string{
		"NOT REVIEWED",
		"XCCDF rule result:",
		"Result of item-state comparison",
		"check result:",
		"item-state result:",
		"OVAL test result:",
		"Automated scan candidate",
		"Automated config candidate",
		"DRAFT: numeric V/SV mapping of SSG results",
		"DRAFT only: independently review the official DISA check",
		"Raw running config SHA-256",
		"Official Cisco benchmark SHA-256",
		"this is that result placed on the DISA rule id.",
		"This checklist does not copy that result onto the DISA rule.",
		"This is the result of the saved running configuration on this device.",
	}
	for _, m := range markers {
		if strings.Contains(c, m) {
			return true
		}
	}
	return false
}
