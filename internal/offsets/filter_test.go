package offsets

import (
	"reflect"
	"testing"
)

func available() map[string]bool {
	return map[string]bool{"orders": true, "orders-dlq": true, "payments": true, "shipping": true}
}

func TestResolveTopicsAllTopics(t *testing.T) {
	got, err := ResolveTopics(available(), TopicSelection{AllTopics: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"orders", "orders-dlq", "payments", "shipping"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolveTopicsExplicitList(t *testing.T) {
	got, err := ResolveTopics(available(), TopicSelection{Topics: []string{"orders", "payments"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"orders", "payments"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolveTopicsUnknownTopicErrors(t *testing.T) {
	if _, err := ResolveTopics(available(), TopicSelection{Topics: []string{"unknown"}}, nil); err == nil {
		t.Error("expected error for unknown topic")
	}
}

func TestResolveTopicsRegex(t *testing.T) {
	got, err := ResolveTopics(available(), TopicSelection{Regex: "orders.*"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"orders", "orders-dlq"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolveTopicsExcludeSubtracts(t *testing.T) {
	got, err := ResolveTopics(available(), TopicSelection{AllTopics: true}, []string{"orders-dlq", "shipping"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"orders", "payments"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestResolveTopicsNoSelectionErrors(t *testing.T) {
	if _, err := ResolveTopics(available(), TopicSelection{}, nil); err == nil {
		t.Error("expected error when no selection mode given")
	}
}
