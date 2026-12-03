# Quickly send a message to Slack

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-slack-alerts-go?style=flat-square)](https://github.com/spatie/laravel-slack-alerts-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-slack-alerts-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-slack-alerts-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-slack-alerts-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-slack-alerts-go)

This package can quickly send alerts to Slack. You can use this to notify yourself of any noteworthy events happening in your app.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

Under the hood, a Laravel Go job communicates with Slack. Use a durable queue connection and a worker to keep Slack outages out of your request. Laravel's `sync` connection executes immediately and returns errors to the caller.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-slack-alerts-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-slack-alerts-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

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

## Usage

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

In a handler, pass its `*web.Request` as the context. From a job or listener, pass its `context.Context`. Always handle the returned error.

## Sending blocks

Slack supports rich formatting using [Block Kit](https://api.slack.com/block-kit). Send a set of blocks with `Blocks`:

```go
err := slackalerts.From(ctx).Blocks(ctx, []map[string]any{
    {"type": "section", "text": map[string]any{
        "type": "mrkdwn", "text": "You have a new subscriber!",
    }},
})
```

## Using multiple webhooks

Add per-channel webhook URLs in your package configuration:

```go
slackalerts.New(func(cfg *slackalerts.Config) {
    cfg.WebhookURLs["marketing"] = "https://hooks.slack.com/services/XXXXXX"
})
```

Choose the webhook with `To`:

```go
err := slackalerts.From(ctx).To("marketing").Message(ctx, "You have a new subscriber!")
```

### Using a custom webhooks

`To` also supports direct HTTP(S) webhook URLs. Only pass trusted URLs, not unvalidated user input.

```go
err := slackalerts.From(ctx).To("https://custom-url.com").Message(ctx, "You have a new subscriber!")
```

### Sending message to an alternative channel

```go
err := slackalerts.From(ctx).ToChannel("subscription_alerts").Message(ctx, "New subscriber!")
```

Modern Slack incoming webhooks ignore channel overrides and always deliver to their installed channel. `ToChannel` only affects legacy webhooks. Use a separate webhook per channel with `To`, or use Slack's Web API with a bot token.

## Queuing

By default, messages are dispatched to the `default` queue on Laravel's configured queue connection. Configure a durable connection and run `laravel queue:work` in production. Database queues need the application's queue tables created with `queue.CreateTables` in a migration.

### Configuring the queue

```dotenv
SLACK_ALERT_QUEUE=queue_name
```

### Changing the queue at runtime

```go
err := slackalerts.From(ctx).OnQueue("some-queue").Message(ctx, "Some message.")
```

### Customizing the job

Embed the default job to change timeouts, retries or delivery behavior. Select the replacement through `Config.Job`. The package registers the returned concrete type with Laravel, so the same job runs after queue serialization.

```go
type SendAlert struct {
    slackalerts.SendToSlackChannelJob
}

func (SendAlert) JobOptions() queue.Options {
    return queue.Options{Tries: 5, Timeout: 10 * time.Second}
}

// In bootstrap/app.go
slackalerts.New(func(cfg *slackalerts.Config) {
    cfg.Job = func(job slackalerts.SendToSlackChannelJob) slackalerts.Job {
        return SendAlert{SendToSlackChannelJob: job}
    }
})
```

Import `go.laravel.com/queue` and `time` for this example. The factory must return the same serializable concrete type every time, including for an empty payload during registration. Jobs must not carry closures or live connections.

The default job allows three attempts and at most three errors. Unlike PHP's unlimited attempts with a three-exception limit, Laravel Go uses an explicit attempt limit. HTTP failures return errors for the worker to retry. Retrying a webhook can deliver duplicates if Slack accepted a request before the connection failed.

## Formatting

### Markdown

You can format your messages with [Slack's markup](https://slack.com/help/articles/202288908-Format-your-messages).

```go
err := slackalerts.Message(ctx, "A message *with some bold statements* and _some italicized text_.")
err = slackalerts.Message(ctx, "<https://spatie.be|This is a link to our homepage>")
```

### Emoji's

You can use the same emoji codes as in Slack, including custom emoji.

```go
err := slackalerts.Message(ctx, ":smile: :custom-code:")
```

### Mentioning

You can use [mentions](https://api.slack.com/reference/surfaces/formatting#mentioning-users) to notify users and groups.

```go
err := slackalerts.Message(ctx, "A message that notifies <@USER_ID> and everyone else who is <!here>")
```

### Icon Change

```go
err := slackalerts.From(ctx).WithIconURL("https://example.com/tiny-icon.jpg").Message(ctx, "Some message.")
err = slackalerts.From(ctx).WithIconEmoji(":smile:").Message(ctx, "Some message.")
```

Modern Slack app webhooks ignore icon overrides. These options only affect legacy webhooks.

### Display Name Change

```go
err := slackalerts.From(ctx).WithUsername("More Descriptive Name").Message(ctx, "Some message.")
```

Modern Slack app webhooks ignore username overrides and use the Slack app's configured name.

### Synchronous Dispatch

Use `Sync(true)` to send immediately before continuing execution. `Sync(false)` restores normal queued dispatch.

```go
err := slackalerts.From(ctx).Sync(true).Message(ctx, "Some message.")
```

### Usage in tests

Use Laravel's HTTP fake to check actual payloads without sending messages to Slack. Use its queue fake when you only need to inspect dispatched jobs.

```go
client := laraveltest.New(t, laravel.Options{
    Packages: []laravel.Package{slackalerts.New()},
}, laraveltest.Env(map[string]string{"SLACK_ALERT_WEBHOOK": "https://hooks.slack.test/alerts"}))
slack := httpclienttest.New(client).
    Respond("https://hooks.slack.test/*", httpclienttest.Text("ok")).
    PreventStrayRequests()

if err := slackalerts.Message(client.Context(), "New subscriber"); err != nil {
    t.Fatal(err)
}
slack.AssertSent(func(req *httpclienttest.Request) bool {
    return req.Data()["text"] == "New subscriber"
})
slack.AssertSentCount(1)
```

Import `go.laravel.com/laraveltest` and `go.laravel.com/httpclienttest` along with the package and Laravel. Laravel test applications execute jobs synchronously unless you install `queuetest.New(client)`.

Missing webhook names, empty URLs and disabled alerts are no-ops. Configured nonempty invalid URLs return errors without exposing the webhook secret. Builders return copies, so channel and identity overrides do not leak into later sends. Empty text and `"0"` remain text messages rather than being treated as blocks.

See the [documentation](https://spatie.be/docs/laravel-slack-alerts-go/v1/introduction).

## Testing

```sh
go test -race ./...
```

## Changelog

Please see [CHANGELOG](CHANGELOG.md) for more information on what has changed recently.

## Contributing

Please see [CONTRIBUTING](CONTRIBUTING.md) for details. Coding agents should read [AGENTS.md](AGENTS.md) and load the relevant skills in `.agents/skills/`.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Niels Vanpachtenbeke](https://github.com/Nielsvanpach)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-slack-alerts-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
