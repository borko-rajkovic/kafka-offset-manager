package offsets

import "testing"

func TestCalculateCopyWithinBounds(t *testing.T) {
	if got := Calculate(ModeCopy, 150, 0, 0, 1000); got != 150 {
		t.Errorf("got %d, want 150", got)
	}
}

func TestCalculateCopyClampsToLatest(t *testing.T) {
	if got := Calculate(ModeCopy, 900, 0, 0, 500); got != 500 {
		t.Errorf("got %d, want 500", got)
	}
}

func TestCalculateShiftPositive(t *testing.T) {
	if got := Calculate(ModeShift, 150, 100, 0, 1000); got != 250 {
		t.Errorf("got %d, want 250", got)
	}
}

func TestCalculateShiftNegative(t *testing.T) {
	if got := Calculate(ModeShift, 100, -20, 0, 1000); got != 80 {
		t.Errorf("got %d, want 80", got)
	}
}

func TestCalculateShiftClampsToEarliest(t *testing.T) {
	if got := Calculate(ModeShift, 20, -100, 10, 1000); got != 10 {
		t.Errorf("got %d, want 10", got)
	}
}

func TestCalculateShiftClampsToLatest(t *testing.T) {
	if got := Calculate(ModeShift, 950, 500, 0, 1000); got != 1000 {
		t.Errorf("got %d, want 1000", got)
	}
}

func TestCalculateResetToEarliest(t *testing.T) {
	if got := Calculate(ModeResetEarliest, 999, 0, 5, 1000); got != 5 {
		t.Errorf("got %d, want 5", got)
	}
}

func TestCalculateResetToLatest(t *testing.T) {
	if got := Calculate(ModeResetLatest, 5, 0, 5, 1000); got != 1000 {
		t.Errorf("got %d, want 1000", got)
	}
}
