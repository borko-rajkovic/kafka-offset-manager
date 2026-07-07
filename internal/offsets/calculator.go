package offsets

// Calculate computes the target offset for a single partition given the
// requested mode. Copied and shifted offsets are clamped to
// [earliestOffset, latestOffset] so a stale source offset or an aggressive
// shift never produces an offset Kafka would reject.
func Calculate(mode Mode, sourceOffset, shiftAmount, earliestOffset, latestOffset int64) int64 {
	var result int64
	switch mode {
	case ModeCopy:
		result = sourceOffset
	case ModeShift:
		result = sourceOffset + shiftAmount
	case ModeResetEarliest:
		result = earliestOffset
	case ModeResetLatest:
		result = latestOffset
	}

	if mode == ModeCopy || mode == ModeShift {
		if result < earliestOffset {
			result = earliestOffset
		}
		if result > latestOffset {
			result = latestOffset
		}
	}

	return result
}
