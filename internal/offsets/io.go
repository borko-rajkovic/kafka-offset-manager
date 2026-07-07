package offsets

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
)

// ExportToFile writes the given offsets as indented JSON, sorted by
// topic/partition for stable, diffable output.
func ExportToFile(path string, group string, entries []Entry) error {
	sorted := make([]Entry, len(entries))
	copy(sorted, entries)
	sort.Slice(sorted, func(i, j int) bool {
		if sorted[i].Topic != sorted[j].Topic {
			return sorted[i].Topic < sorted[j].Topic
		}
		return sorted[i].Partition < sorted[j].Partition
	})

	data, err := json.MarshalIndent(ExportedOffsets{Group: group, Offsets: sorted}, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding offsets: %w", err)
	}

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}
	return nil
}

// ImportFromFile reads back a file previously written by ExportToFile.
func ImportFromFile(path string) (ExportedOffsets, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ExportedOffsets{}, fmt.Errorf("reading %s: %w", path, err)
	}

	var result ExportedOffsets
	if err := json.Unmarshal(data, &result); err != nil {
		return ExportedOffsets{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	if len(result.Offsets) == 0 {
		return ExportedOffsets{}, fmt.Errorf("%s contains no offsets", path)
	}
	return result, nil
}
