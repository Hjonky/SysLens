package tracer

// OpenStatus converts an openat return value to a SysLens status.
func OpenStatus(ret int64) string {
	// Handle successful opens, missing files, and other errors.
	switch {
	case ret >= 0:
		return "opened"
	case ret == -2:
		return "not_found"
	default:
		return "error"
	}
}
