package telesink

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	Version = "1.0.0"
	sdkName = "telesink.go"
)

var (
	logger     = log.New(os.Stderr, "[Telesink] ", log.LstdFlags)
	httpClient = &http.Client{}
)

func endpoint() string { return os.Getenv("TELESINK_ENDPOINT") }
func enabled() bool    { return os.Getenv("TELESINK_DISABLED") == "" }

func uuidV4() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}

type Event struct {
	Event          string                 `json:"event"`
	Text           string                 `json:"text"`
	Emoji          string                 `json:"emoji,omitempty"`
	Properties     map[string]interface{} `json:"properties,omitempty"`
	OccurredAt     time.Time              `json:"-"`
	IdempotencyKey string                 `json:"-"`
	Endpoint       string                 `json:"-"`
}

type payload struct {
	Event          string                 `json:"event"`
	Text           string                 `json:"text"`
	Emoji          string                 `json:"emoji,omitempty"`
	Properties     map[string]interface{} `json:"properties,omitempty"`
	OccurredAt     string                 `json:"occurred_at"`
	IdempotencyKey string                 `json:"idempotency_key"`
	SDK            map[string]string      `json:"sdk"`
}

func Track(e Event) bool {
	if !enabled() {
		return false
	}

	ep := e.Endpoint
	if ep == "" {
		ep = endpoint()
	}
	if ep == "" {
		return false
	}

	if e.OccurredAt.IsZero() {
		e.OccurredAt = time.Now().UTC()
	}
	if e.IdempotencyKey == "" {
		e.IdempotencyKey = uuidV4()
	}

	p := payload{
		Event:          e.Event,
		Text:           e.Text,
		Emoji:          e.Emoji,
		Properties:     e.Properties,
		OccurredAt:     e.OccurredAt.Format(time.RFC3339),
		IdempotencyKey: e.IdempotencyKey,
		SDK:            map[string]string{"name": sdkName, "version": Version},
	}

	body, err := json.Marshal(p)
	if err != nil {
		logger.Printf("marshal payload: %v", err)
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, ep, bytes.NewReader(body))
	if err != nil {
		logger.Printf("build request: %v", err)
		return false
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", fmt.Sprintf("%s/%s", sdkName, Version))
	req.Header.Set("Idempotency-Key", e.IdempotencyKey)

	resp, err := httpClient.Do(req)
	if err != nil {
		logger.Printf("send event: %v", err)
		return false
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	return resp.StatusCode >= 200 && resp.StatusCode < 300
}
