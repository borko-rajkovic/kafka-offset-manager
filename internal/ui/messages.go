package ui

import (
	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
	"github.com/borkorajkovic/kafka-offset-manager/internal/offsets"
)

type connectResultMsg struct {
	activeConfigFilePath string
	client               *kafka.Client
	err                  error
}

type groupsLoadedMsg struct {
	groups []kafka.GroupInfo
	err    error
}

type groupDetailLoadedMsg struct {
	group      string
	committed  map[kafka.TopicPartition]int64
	partitions []kafka.TopicPartition
	latest     map[kafka.TopicPartition]int64
	err        error
}

type sourceGroupLoadedMsg struct {
	group   string
	offsets map[kafka.TopicPartition]int64
	err     error
}

type sourceFileLoadedMsg struct {
	exported offsets.ExportedOffsets
	err      error
}

type clusterTopicsLoadedMsg struct {
	topics []string
	err    error
}

type planComputedMsg struct {
	changes []offsets.Change
	skipped []kafka.TopicPartition
	err     error
}

type commitStepMsg struct {
	index int
	err   error
}

type exportDoneMsg struct {
	path string
	err  error
}

type groupDeletedMsg struct {
	group string
	err   error
}
