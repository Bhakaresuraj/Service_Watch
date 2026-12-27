package monitoring

// Evaluate decides the new status of a service using the thresholds.
//
//	current:  the status stored in the services table (UNKNOWN, UP or DOWN)
//	recent:   the latest check statuses, NEWEST FIRST (includes the check
//	          that was just saved)
//
// Rules:
//   - A service becomes DOWN after `failureThreshold` failed checks in a row.
//   - A DOWN service becomes UP after `recoveryThreshold` good checks in a row.
//   - A brand-new (UNKNOWN) service becomes UP on its first good check.
//
// Because of the thresholds, one slow or failed request does not
// raise a false alarm.
func Evaluate(current string, failureThreshold, recoveryThreshold int, recent []string) string {
	if len(recent) == 0 {
		return current
	}

	switch current {
	case "DOWN":
		if consecutive(recent, "UP") >= recoveryThreshold {
			return "UP"
		}
		return "DOWN"

	case "UP":
		if consecutive(recent, "DOWN") >= failureThreshold {
			return "DOWN"
		}
		return "UP"

	default: // UNKNOWN
		if recent[0] == "UP" {
			return "UP"
		}
		if consecutive(recent, "DOWN") >= failureThreshold {
			return "DOWN"
		}
		return "UNKNOWN"
	}
}

// consecutive counts how many entries at the start of the list equal `status`.
func consecutive(recent []string, status string) int {
	count := 0
	for _, s := range recent {
		if s != status {
			break
		}
		count++
	}
	return count
}
