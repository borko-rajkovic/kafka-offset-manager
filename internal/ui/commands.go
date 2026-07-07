package ui

import (
	"context"
	"sort"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/borkorajkovic/kafka-offset-manager/internal/kafka"
	"github.com/borkorajkovic/kafka-offset-manager/internal/offsets"
)

const opTimeout = 30 * time.Second

func connectCmd(configPath string) tea.Cmd {
	return func() tea.Msg {
		props, err := kafka.LoadProperties(configPath)
		if err != nil {
			return connectResultMsg{err: err}
		}
		client, err := kafka.Connect(props)
		return connectResultMsg{activeConfigFilePath: configPath, client: client, err: err}
	}
}

func loadGroupsCmd(client *kafka.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		groups, err := client.ListGroups(ctx)
		return groupsLoadedMsg{groups: groups, err: err}
	}
}

// loadGroupDetailCmd loads a group's committed offsets, then expands to
// every partition of the topics involved (via cluster metadata) so
// partitions the group hasn't committed an offset for yet still show up as
// a row instead of silently disappearing (e.g. 19/20 partitions covered).
func loadGroupDetailCmd(client *kafka.Client, group string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()

		committed, err := client.GroupOffsets(ctx, group)
		if err != nil {
			return groupDetailLoadedMsg{group: group, err: err}
		}

		topics := topicsOf(committed)
		partitions, err := client.TopicPartitions(ctx, topics)
		if err != nil {
			return groupDetailLoadedMsg{group: group, err: err}
		}

		latest, err := client.LatestOffsets(ctx, topics)
		return groupDetailLoadedMsg{group: group, committed: committed, partitions: partitions, latest: latest, err: err}
	}
}

func loadSourceGroupCmd(client *kafka.Client, group string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		offs, err := client.GroupOffsets(ctx, group)
		return sourceGroupLoadedMsg{group: group, offsets: offs, err: err}
	}
}

func loadSourceFileCmd(path string) tea.Cmd {
	return func() tea.Msg {
		exported, err := offsets.ImportFromFile(path)
		return sourceFileLoadedMsg{exported: exported, err: err}
	}
}

// loadClusterTopicsCmd lists every topic on the cluster, independent of any
// group's committed data. This is what lets the topic-selection screen
// offer a topic that no group has ever committed offsets for.
func loadClusterTopicsCmd(client *kafka.Client) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		topics, err := client.ListTopicNames(ctx)
		return clusterTopicsLoadedMsg{topics: topics, err: err}
	}
}

// computePlanCmd resolves every partition of the selected topics (from
// cluster metadata, not just the source's coverage), then computes the
// resulting plan, mirroring the Java CLI's buildPlannedChanges. Copy/Shift
// need a source offset to work from; a partition the source has no offset
// for is skipped (reported, not silently dropped) rather than guessed at.
// Reset-to-earliest/latest need no source offset at all, so they apply to
// every partition of the selected topics — this is what lets a partition
// with no committed offset anywhere (a brand new group, or a topic that
// gained partitions) get one inserted.
func computePlanCmd(
	client *kafka.Client,
	sourceOffsets map[kafka.TopicPartition]int64,
	targetGroup string,
	selectedTopics []string,
	mode offsets.Mode,
	shiftAmount int64,
) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()

		if len(selectedTopics) == 0 {
			return planComputedMsg{}
		}

		partitions, err := client.TopicPartitions(ctx, selectedTopics)
		if err != nil {
			return planComputedMsg{err: err}
		}
		if len(partitions) == 0 {
			return planComputedMsg{}
		}

		earliest, err := client.EarliestOffsets(ctx, selectedTopics)
		if err != nil {
			return planComputedMsg{err: err}
		}
		latest, err := client.LatestOffsets(ctx, selectedTopics)
		if err != nil {
			return planComputedMsg{err: err}
		}
		target, err := client.GroupOffsets(ctx, targetGroup)
		if err != nil {
			return planComputedMsg{err: err}
		}

		sort.Slice(partitions, func(i, j int) bool {
			if partitions[i].Topic != partitions[j].Topic {
				return partitions[i].Topic < partitions[j].Topic
			}
			return partitions[i].Partition < partitions[j].Partition
		})

		needsSourceOffset := mode == offsets.ModeCopy || mode == offsets.ModeShift

		changes := make([]offsets.Change, 0, len(partitions))
		var skipped []kafka.TopicPartition
		for _, tp := range partitions {
			src, hasSrc := sourceOffsets[tp]
			if needsSourceOffset && !hasSrc {
				skipped = append(skipped, tp)
				continue
			}

			earliestOffset := earliest[tp]
			latestOffset, ok := latest[tp]
			if !ok {
				latestOffset = src
			}

			var currentTarget *int64
			if v, ok := target[tp]; ok {
				current := v
				currentTarget = &current
			}

			changes = append(changes, offsets.Change{
				Topic:         tp.Topic,
				Partition:     tp.Partition,
				SourceOffset:  src,
				CurrentTarget: currentTarget,
				NewOffset:     offsets.Calculate(mode, src, shiftAmount, earliestOffset, latestOffset),
			})
		}

		return planComputedMsg{changes: changes, skipped: skipped}
	}
}

func commitOneCmd(client *kafka.Client, group string, change offsets.Change, index int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		tp := kafka.TopicPartition{Topic: change.Topic, Partition: change.Partition}
		err := client.CommitOffset(ctx, group, tp, change.NewOffset)
		return commitStepMsg{index: index, err: err}
	}
}

func exportEntriesCmd(path, group string, entries []offsets.Entry) tea.Cmd {
	return func() tea.Msg {
		err := offsets.ExportToFile(path, group, entries)
		return exportDoneMsg{path: path, err: err}
	}
}

func deleteGroupCmd(client *kafka.Client, group string) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
		defer cancel()
		err := client.DeleteGroup(ctx, group)
		return groupDeletedMsg{group: group, err: err}
	}
}

func topicsOf(m map[kafka.TopicPartition]int64) []string {
	set := map[string]bool{}
	for tp := range m {
		set[tp.Topic] = true
	}
	result := make([]string, 0, len(set))
	for t := range set {
		result = append(result, t)
	}
	sort.Strings(result)
	return result
}

func committedToEntries(m map[kafka.TopicPartition]int64) []offsets.Entry {
	entries := make([]offsets.Entry, 0, len(m))
	for tp, off := range m {
		entries = append(entries, offsets.Entry{Topic: tp.Topic, Partition: tp.Partition, Offset: off})
	}
	return entries
}

func changesToEntries(changes []offsets.Change) []offsets.Entry {
	entries := make([]offsets.Entry, len(changes))
	for i, c := range changes {
		entries[i] = offsets.Entry{Topic: c.Topic, Partition: c.Partition, Offset: c.NewOffset}
	}
	return entries
}
