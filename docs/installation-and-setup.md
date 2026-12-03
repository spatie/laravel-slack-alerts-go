---
title: Installation
weight: 2
---

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

```sh
go get github.com/spatie/laravel-slack-alerts-go@v0.1.0
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-slack-alerts-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{ slackalerts.New() },
    }
}
```

Set `SLACK_ALERT_WEBHOOK` to a valid Slack webhook URL. Learn how to get one [in the Slack API docs](https://api.slack.com/messaging/webhooks).

Optional settings are `SLACK_ALERT_ENABLED` (default `true`) and `SLACK_ALERT_QUEUE` (default `default`). Configuration callbacks passed to `New` override environment defaults. There is no config file to publish in Go.
