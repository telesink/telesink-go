# Telesink SDK for Go

Official Go client for [telesink.com](https://telesink.com) — real-time event tracking.

## Installation

```bash
go get github.com/telesink/telesink-go
```

## Configuration

```bash
export TELESINK_ENDPOINT="https://app.telesink.com/api/v1/sinks/your_sink_token_here/events"
```

To disable (tests/dev):

```bash
export TELESINK_DISABLED=true
```

## Usage

```go
import "github.com/telesink/telesink-go"

telesink.Track(telesink.Event{
    Event:  "User signed up",
    Text:   "user@example.com",
    Emoji:  "👤",
    Properties: map[string]interface{}{
        "user_id": 123,
        "plan":    "pro",
    },
    // OccurredAt and IdempotencyKey are auto-filled
})
```

You can override the endpoint per call:

```go
telesink.Track(telesink.Event{
    Event:    "Job succeeded",
    Text:     "ProcessUserData",
    Endpoint: os.Getenv("TELESINK_ACTIVEJOB_ENDPOINT"),
})
```

## License

MIT (see [LICENSE.md](/LICENSE.md)).
