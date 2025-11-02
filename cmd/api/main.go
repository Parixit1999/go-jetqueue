package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/nats-io/nats.go/jetstream"
    "github.com/nats-io/nats.go"
    "github.com/Parixit1999/go-jetqueue/internal/jet"
    "github.com/Parixit1999/go-jetqueue/internal/jobs"
)

func main() {
    ctx := context.Background()
    natsURL := getenv("NATS_URL", nats.DefaultURL)

    jc, err := jet.Connect(ctx, natsURL)
    if err != nil { log.Fatal(err) }

    mux := http.NewServeMux()

    mux.HandleFunc("POST /v1/jobs", func(w http.ResponseWriter, r *http.Request) {
        var j jobs.Job
        if err := json.NewDecoder(r.Body).Decode(&j); err != nil {
            http.Error(w, err.Error(), 400); return
        }
        if err := j.Validate(); err != nil {
            http.Error(w, err.Error(), 400); return
        }
        if j.IdempotencyKey == "" { j.IdempotencyKey = j.Hash() }

        msg, _ := json.Marshal(j)
        ack, err := jc.Js.Publish(ctx, jet.Subject, msg,
            jetstream.WithMsgID(j.IdempotencyKey))
        if err != nil {
            http.Error(w, err.Error(), 500); return
        }
        w.Header().Set("Content-Type", "application/json")
        _ = json.NewEncoder(w).Encode(map[string]any{
            "id": j.IdempotencyKey, "seq": ack.Sequence,
        })
    })

    mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
        w.WriteHeader(200); _, _ = w.Write([]byte("ok"))
    })

    srv := &http.Server{
        Addr:         ":8080",
        Handler:      mux,
        ReadTimeout:  5 * time.Second,
        WriteTimeout: 10 * time.Second,
    }
    log.Println("api listening on :8080")
    log.Fatal(srv.ListenAndServe())
}

func getenv(k, d string) string {
    if v := os.Getenv(k); v != "" { return v }
    return d
}
