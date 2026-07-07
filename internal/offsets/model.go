// Package offsets contains the pure offset-selection and offset-calculation
// logic shared by every screen of the TUI. It has no dependency on Kafka or
// on the UI layer, mirroring the design of the Java CLI's TopicFilter /
// OffsetCalculator / OutputFormatter classes.
package offsets

// Mode selects how a target offset is derived from a source offset.
type Mode int

const (
	ModeCopy Mode = iota
	ModeShift
	ModeResetEarliest
	ModeResetLatest
)

func (m Mode) String() string {
	switch m {
	case ModeCopy:
		return "copy"
	case ModeShift:
		return "shift"
	case ModeResetEarliest:
		return "reset-to-earliest"
	case ModeResetLatest:
		return "reset-to-latest"
	default:
		return "unknown"
	}
}

// Change describes one partition's planned (or applied) offset change.
type Change struct {
	Topic         string `json:"topic"`
	Partition     int32  `json:"partition"`
	SourceOffset  int64  `json:"sourceOffset"`
	CurrentTarget *int64 `json:"currentTargetOffset,omitempty"`
	NewOffset     int64  `json:"newOffset"`
}

// Entry is a single topic/partition/offset triple, used for the JSON
// export/import file format.
type Entry struct {
	Topic     string `json:"topic"`
	Partition int32  `json:"partition"`
	Offset    int64  `json:"offset"`
}

// ExportedOffsets is the on-disk JSON format written by "export" and read
// back by "import from file".
type ExportedOffsets struct {
	Group   string  `json:"group"`
	Offsets []Entry `json:"offsets"`
}
