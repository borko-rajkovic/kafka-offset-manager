package offsets

import (
	"fmt"
	"regexp"
	"sort"
)

// TopicSelection mirrors the CLI's --all-topics / --topics / --regex
// options: exactly one of these should be set.
type TopicSelection struct {
	AllTopics bool
	Topics    []string
	Regex     string
}

// ResolveTopics resolves the final set of topics to operate on from the
// available topics (i.e. those with committed offsets in the source) and
// the user's selection, then subtracts excludeTopics.
func ResolveTopics(available map[string]bool, sel TopicSelection, excludeTopics []string) ([]string, error) {
	selected := map[string]bool{}

	switch {
	case sel.AllTopics:
		for topic := range available {
			selected[topic] = true
		}
	case sel.Regex != "":
		re, err := regexp.Compile(sel.Regex)
		if err != nil {
			return nil, fmt.Errorf("invalid regex: %w", err)
		}
		for topic := range available {
			if re.MatchString(topic) {
				selected[topic] = true
			}
		}
	case len(sel.Topics) > 0:
		for _, topic := range sel.Topics {
			if !available[topic] {
				return nil, fmt.Errorf("topic %q has no committed offsets in the source", topic)
			}
			selected[topic] = true
		}
	default:
		return nil, fmt.Errorf("one of all-topics, topics, or regex must be specified")
	}

	for _, topic := range excludeTopics {
		delete(selected, topic)
	}

	result := make([]string, 0, len(selected))
	for topic := range selected {
		result = append(result, topic)
	}
	sort.Strings(result)
	return result, nil
}
