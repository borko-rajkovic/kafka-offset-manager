package kafka

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kerr"
	"github.com/twmb/franz-go/pkg/kgo"
)

// TopicPartition identifies a single partition.
type TopicPartition struct {
	Topic     string
	Partition int32
}

// GroupInfo is a consumer group as returned by ListGroups.
type GroupInfo struct {
	Name  string
	State string
}

// Client is a thin wrapper around kadm.Client exposing only what the TUI
// needs, keeping the franz-go/kadm API out of the UI layer.
type Client struct {
	kgoClient        *kgo.Client
	admin            *kadm.Client
	bootstrapServers string
}

// Connect dials the cluster and verifies connectivity before returning.
// bootstrapServers may be empty if props' bootstrap.servers supplies it —
// see BuildOpts.
func Connect(props Properties) (*Client, error) {
	resolved, opts, err := BuildOpts(props)
	if err != nil {
		return nil, err
	}

	kgoClient, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("creating kafka client: %w", err)
	}
	admin := kadm.NewClient(kgoClient)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if _, err := admin.ListBrokers(ctx); err != nil {
		kgoClient.Close()
		return nil, fmt.Errorf("connecting to cluster: %w", err)
	}

	return &Client{kgoClient: kgoClient, admin: admin, bootstrapServers: resolved}, nil
}

// BootstrapServers returns the bootstrap servers actually used to connect
// (whichever of the typed value / config file's bootstrap.servers resolved),
// so the UI can show the user which cluster they're on.
func (c *Client) BootstrapServers() string {
	return c.bootstrapServers
}

func (c *Client) Close() {
	c.kgoClient.Close()
}

// ListGroups returns every consumer group visible on the cluster, sorted by name.
func (c *Client) ListGroups(ctx context.Context) ([]GroupInfo, error) {
	groups, err := c.admin.ListGroups(ctx)
	if err != nil {
		return nil, err
	}

	result := make([]GroupInfo, 0, len(groups))
	for _, g := range groups {
		result = append(result, GroupInfo{Name: g.Group, State: g.State})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

// GroupOffsets returns the committed offset for every partition the given
// group has offsets for. A group that doesn't exist yet (e.g. a brand new
// copy-offsets target) is not an error: it simply has no committed offsets.
func (c *Client) GroupOffsets(ctx context.Context, group string) (map[TopicPartition]int64, error) {
	resp, err := c.admin.FetchOffsets(ctx, group)
	if err != nil {
		if errors.Is(err, kerr.GroupIDNotFound) {
			return map[TopicPartition]int64{}, nil
		}
		return nil, err
	}
	if err := resp.Error(); err != nil {
		if errors.Is(err, kerr.GroupIDNotFound) {
			return map[TopicPartition]int64{}, nil
		}
		return nil, err
	}

	result := map[TopicPartition]int64{}
	resp.Each(func(o kadm.OffsetResponse) {
		result[TopicPartition{Topic: o.Topic, Partition: o.Partition}] = o.At
	})
	return result, nil
}

// EarliestOffsets returns each partition's earliest available offset for the given topics.
func (c *Client) EarliestOffsets(ctx context.Context, topics []string) (map[TopicPartition]int64, error) {
	return c.listOffsets(ctx, topics, c.admin.ListStartOffsets)
}

// LatestOffsets returns each partition's latest (log end) offset for the given topics.
func (c *Client) LatestOffsets(ctx context.Context, topics []string) (map[TopicPartition]int64, error) {
	return c.listOffsets(ctx, topics, c.admin.ListEndOffsets)
}

func (c *Client) listOffsets(
	ctx context.Context,
	topics []string,
	fn func(context.Context, ...string) (kadm.ListedOffsets, error),
) (map[TopicPartition]int64, error) {
	if len(topics) == 0 {
		return map[TopicPartition]int64{}, nil
	}

	listed, err := fn(ctx, topics...)
	if err != nil {
		return nil, err
	}
	if err := listed.Error(); err != nil {
		return nil, err
	}

	result := map[TopicPartition]int64{}
	listed.Each(func(o kadm.ListedOffset) {
		result[TopicPartition{Topic: o.Topic, Partition: o.Partition}] = o.Offset
	})
	return result, nil
}

// ListTopicNames returns every non-internal topic on the cluster, sorted.
// Unlike offsets fetched from a group or file, this is independent of any
// group's committed data, so it's what lets callers target a topic that no
// group has ever committed offsets for.
func (c *Client) ListTopicNames(ctx context.Context) ([]string, error) {
	details, err := c.admin.ListTopics(ctx)
	if err != nil {
		return nil, err
	}
	if err := details.Error(); err != nil {
		return nil, err
	}

	names := make([]string, 0, len(details))
	for name := range details {
		names = append(names, name)
	}
	sort.Strings(names)
	return names, nil
}

// TopicPartitions returns every partition of the given topics, as known by
// cluster metadata. This includes partitions with no committed offset in
// any group, which is what lets callers insert offsets for a brand-new
// group or fill in a topic's partitions a group never fully covered.
func (c *Client) TopicPartitions(ctx context.Context, topics []string) ([]TopicPartition, error) {
	if len(topics) == 0 {
		return nil, nil
	}

	details, err := c.admin.ListTopics(ctx, topics...)
	if err != nil {
		return nil, err
	}
	if err := details.Error(); err != nil {
		return nil, err
	}

	var result []TopicPartition
	for topic, detail := range details {
		for partition := range detail.Partitions {
			result = append(result, TopicPartition{Topic: topic, Partition: partition})
		}
	}
	sort.Slice(result, func(i, j int) bool {
		if result[i].Topic != result[j].Topic {
			return result[i].Topic < result[j].Topic
		}
		return result[i].Partition < result[j].Partition
	})
	return result, nil
}

// CommitOffset alters a single partition's committed offset for group,
// used so the caller can report incremental progress while applying a plan.
func (c *Client) CommitOffset(ctx context.Context, group string, tp TopicPartition, offset int64) error {
	req := kadm.Offsets{
		tp.Topic: {
			tp.Partition: kadm.Offset{Topic: tp.Topic, Partition: tp.Partition, At: offset},
		},
	}

	resp, err := c.admin.CommitOffsets(ctx, group, req)
	if err != nil {
		return err
	}
	return resp.Error()
}

// DeleteGroup deletes a consumer group. The broker itself rejects deleting
// a group that still has active members (GROUP_NOT_EMPTY) — callers should
// still check GroupInfo.State first (see IsGroupEmpty) for a faster,
// clearer failure before round-tripping to the broker.
func (c *Client) DeleteGroup(ctx context.Context, group string) error {
	resp, err := c.admin.DeleteGroups(ctx, group)
	if err != nil {
		return err
	}
	return resp.Error()
}

// IsGroupEmpty reports whether a group's state (as returned by ListGroups)
// means it has no active consumers and is safe to delete. "Stable",
// "PreparingRebalance", and "CompletingRebalance" all mean at least one
// member is currently connected.
func IsGroupEmpty(state string) bool {
	return state == "Empty" || state == "Dead"
}
