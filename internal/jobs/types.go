package jobs

import (
    "crypto/sha256"
    "encoding/hex"
    "encoding/json"
    "errors"
)

type Job struct {
    ID            string            `json:"id"`
    Type          string            `json:"type"`
    Payload       map[string]any    `json:"payload"`
    IdempotencyKey string           `json:"idempotency_key"`
    Metadata      map[string]string `json:"metadata,omitempty"`
}

func (j *Job) Validate() error {
    if j.Type == "" { return errors.New("type required") }
    if j.Payload == nil { return errors.New("payload required") }
    return nil
}

func (j *Job) Hash() string {
    b, _ := json.Marshal(j)
    h := sha256.Sum256(b)
    return hex.EncodeToString(h[:])
}
