// Command fakebroker runs an in-memory fake Kafka cluster (github.com/twmb/franz-go/pkg/kfake)
// seeded with a couple of topics, some records, and one consumer group with
// committed offsets. It's a throwaway dev/demo aid for trying out
// kafka-offset-manager without a real Kafka cluster.
package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kfake"
	"github.com/twmb/franz-go/pkg/kgo"
)

func main() {
	cluster, err := kfake.NewCluster(
		kfake.SeedTopics(3, "orders", "payments", "shipping"),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "starting fake cluster:", err)
		os.Exit(1)
	}
	defer cluster.Close()

	addrs := cluster.ListenAddrs()
	fmt.Println("fake Kafka cluster listening on:", addrs[0])

	if err := seed(addrs[0]); err != nil {
		fmt.Fprintln(os.Stderr, "seeding data:", err)
		os.Exit(1)
	}
	fmt.Println("seeded topics orders/payments/shipping with records and committed 'old-group' offsets")
	fmt.Println(`try: echo "bootstrap.servers=` + addrs[0] + `" > dev.properties && go run .`)
	fmt.Println("(the connect screen lists *.properties files in the current directory to pick from)")
	fmt.Println("press ctrl+c to stop")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig
}

func seed(bootstrap string) error {
	ctx := context.Background()

	client, err := kgo.NewClient(kgo.SeedBrokers(bootstrap))
	if err != nil {
		return err
	}
	defer client.Close()
	admin := kadm.NewClient(client)

	topics := []string{"orders", "payments", "shipping"}
	for _, topic := range topics {
		for partition := int32(0); partition < 3; partition++ {
			for i := 0; i < 10; i++ {
				record := &kgo.Record{Topic: topic, Partition: partition, Value: []byte("seed-record")}
				if err := client.ProduceSync(ctx, record).FirstErr(); err != nil {
					return fmt.Errorf("producing to %s/%d: %w", topic, partition, err)
				}
			}
		}
	}

	offsets := kadm.Offsets{}
	for _, topic := range topics {
		offsets[topic] = map[int32]kadm.Offset{}
		for partition := int32(0); partition < 3; partition++ {
			offsets[topic][partition] = kadm.Offset{Topic: topic, Partition: partition, At: 5}
		}
	}
	if _, err := admin.CommitOffsets(ctx, "old-group", offsets); err != nil {
		return fmt.Errorf("committing old-group offsets: %w", err)
	}

	return nil
}
