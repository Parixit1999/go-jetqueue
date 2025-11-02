package jet

import (
    "context"
    "time"

    "github.com/nats-io/nats.go/jetstream"
    "github.com/nats-io/nats.go"
)

type Client struct {
    Nc  *nats.Conn
    Js  jetstream.JetStream
    Str jetstream.Stream
}

const (
    StreamName = "JOBS"
    Subject    = "jobs.submit"
    DLQSubject = "jobs.dlq"
)

func Connect(ctx context.Context, url string) (*Client, error) {
    nc, err := nats.Connect(url,
        nats.Name("go-jetqueue"),
        nats.MaxReconnects(-1),
        nats.ReconnectWait(2*time.Second),
    )
    if err != nil { return nil, err }

    js, err := jetstream.New(nc)
    if err != nil { return nil, err }

    str, err := js.CreateOrUpdateStream(ctx, jetstream.StreamConfig{
        Name:     StreamName,
        Subjects: []string{Subject, DLQSubject},
        Storage:  jetstream.FileStorage,
        Replicas: 1,
        Discard:  jetstream.DiscardOld,
    })
    if err != nil { return nil, err }

    return &Client{Nc: nc, Js: js, Str: str}, nil
}
