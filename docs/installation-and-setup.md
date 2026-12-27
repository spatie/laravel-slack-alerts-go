---
title: Installation
weight: 2
---

## Upgrading to v0.1.4

Upgrade Laravel Go to v0.7.0 with this package. Apply the [v0.6 and v0.7 migration steps](https://github.com/laravel/go-framework/blob/v0.7.0/docs/upgrade.md) in order. Check inferred table and resource parameter names, custom commands and jobs, and decimal comparisons before deploying.

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.7.0`.

You can install the package via Go modules:

```sh
go get github.com/spatie/laravel-slack-alerts-go@v0.1.4
```

Install the package explicitly in `bootstrap/app.go`:

```go
import (
    "github.com/spatie/laravel-slack-alerts-go"
    laravel "go.laravel.com"
)

func Options() laravel.Options {
    return laravel.Options{
        Packages: []laravel.Package{slackalerts.New()},
    }
}
```

You can set a `SLACK_ALERT_WEBHOOK` env variable containing a valid Slack webhook URL. You can learn how to get a webhook URL [in the Slack API docs](https://api.slack.com/messaging/webhooks).

Alternatively, you can configure the package in `bootstrap/app.go`:

```go
slackalerts.New(func(cfg *slackalerts.Config) {
    cfg.Enabled = true
    cfg.WebhookURLs["default"] = "https://hooks.slack.com/services/XXXXXX"
    cfg.Queue = "default"
})
```

Configuration callbacks override environment defaults. `SLACK_ALERT_ENABLED` defaults to `true` and `SLACK_ALERT_QUEUE` defaults to `default`. You can also [customize the job](queuing#customizing-the-job) with `Config.Job`. There is no config file to publish or service provider to auto-discover in Go. The package's `Register` method registers its settings and job when Laravel starts.
