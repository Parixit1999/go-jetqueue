package main

import (
    "context"
    "encoding/json"
    "log"
    "math"
    "os"
    "time"

    "github.com/nats-io/nats.go/jetstream"
    "github.com/Parixit1999/go-jetqueue/internal/jet"
    "github.com/Parixit1999/go-jetqueue/internal/jobs"
)

func main() {
    ctx := context.Background()
    jc, err := jet.Connect(ctx, getenv("NATS_URL", "nats://localhost:4222"))
    if err != nil { log.Fatal(err) }

    cons, err := jc.Js.CreateOrUpdateConsumer(ctx, jet.StreamName, jetstream.ConsumerConfig{
        Name:          "worker-a",
        Durable:       "worker-a",
        AckPolicy:     jetstream.AckExplicitPolicy,
        MaxDeliver:    5,
        DeliverPolicy: jetstream.DeliverAllPolicy,
        BackOff:       []time.Duration{time.Second, 3 * time.Second, 10 * time.Second},
    })
    if err != nil { log.Fatal(err) }

    sub, err := cons.Consume(func(msg jetstream.Msg) {
        var j jobs.Job
        if err := json.Unmarshal(msg.Data(), &j); err != nil {
            log.Println("decode error:", err)
            _ = toDLQ(ctx, jc, msg.Data()); _ = msg.Ack()
            return
        }

        if err := handle(j); err != nil {
            // delivery count from metadata
            deliveries := 1
            if md, mdErr := msg.Metadata(); mdErr == nil && md != nil {
                deliveries = int(md.NumDelivered)
            }
            _ = msg.NakWithDelay(backoff(deliveries))
            return
        }
        _ = msg.Ack()
    })
    if err != nil { log.Fatal(err) }
    defer sub.Drain()
    select {}
}

func handle(j jobs.Job) error {
    switch j.Type {
    case "email":
        time.Sleep(200 * time.Millisecond)
    case "thumbnail":
        time.Sleep(1200 * time.Millisecond)
    default:
        time.Sleep(400 * time.Millisecond)
    }
    return nil
}

func backoff(deliveries int) time.Duration {
    return time.Duration(math.Min(60, math.Pow(2, float64(deliveries)))) * time.Second
}

func toDLQ(ctx context.Context, jc *jet.Client, data []byte) error {
    _, err := jc.Js.Publish(ctx, jet.DLQSubject, data)
    return err
}

func getenv(k, d string) string {
    if v := os.Getenv(k); v != "" { return v }
    return d
}
