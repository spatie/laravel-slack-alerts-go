# Quickly send a message to Slack

[![Latest version](https://img.shields.io/github/v/release/spatie/laravel-slack-alerts-go?style=flat-square)](https://github.com/spatie/laravel-slack-alerts-go/releases)
[![Tests](https://img.shields.io/github/actions/workflow/status/spatie/laravel-slack-alerts-go/ci.yml?branch=main&style=flat-square)](https://github.com/spatie/laravel-slack-alerts-go/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/spatie/laravel-slack-alerts-go.svg)](https://pkg.go.dev/github.com/spatie/laravel-slack-alerts-go)

This package can quickly send alerts to Slack. You can use this to notify yourself of any noteworthy events happening in your app.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

Under the hood, a job is used to communicate with Slack. With a durable queue connection and a worker, this prevents your app from failing in case Slack is down. Laravel's `sync` connection executes immediately and returns errors to the caller.

Want to send alerts to Discord instead? Check out [laravel-discord-alerts](https://github.com/spatie/laravel-discord-alerts) for PHP.

## Support us

[<img src="https://spatie.be/github-ad-image/laravel-slack-alerts-go.jpg" alt="Support Spatie's open source work" width="419px" />](https://spatie.be/github-ad-click/laravel-slack-alerts-go)

We invest a lot of resources into creating [best in class open source packages](https://spatie.be/open-source). You can support us by [buying one of our paid products](https://spatie.be/open-source/support-us).

We highly appreciate you sending us a postcard from your hometown, mentioning which of our package(s) you are using. You'll find our address on [our contact page](https://spatie.be/about-us). We publish all received postcards on [our virtual postcard wall](https://spatie.be/open-source/postcards).

## Installation

Requires Go 1.27 or newer and Laravel Go `go.laravel.com v0.1.0`.

You can install the package via Go modules:

```sh
go get github.com/spatie/laravel-slack-alerts-go@v0.1.1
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

Configuration callbacks override environment defaults. `SLACK_ALERT_ENABLED` defaults to `true` and `SLACK_ALERT_QUEUE` defaults to `default`. You can also [customize the job](#customizing-the-job) with `Config.Job`. There is no config file to publish or service provider to auto-discover in Go. The package's `Register` method registers its settings and job when Laravel starts.

## Usage

To send a message to Slack, simply call `slackalerts.Message()` and pass it any message you want.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

In a handler, pass its `*web.Request` as `ctx`. From a job or listener, pass its `context.Context`. The examples capture the error in `err`. Return or handle it in your application.

## Sending blocks

Slack supports sending rich formatting using their [Block Kit](https://api.slack.com/block-kit) API, you can send a set of blocks using the `Blocks()` function:

```go
err := slackalerts.Blocks(ctx, []map[string]any{
    {"type": "section", "text": map[string]any{
        "type": "mrkdwn", "text": "You have a new subscriber to the newsletter!",
    }},
})
```

## Using multiple webhooks

You can also use an alternative webhook, by specifying extra ones in the package configuration in `bootstrap/app.go`.

```go
slackalerts.New(func(cfg *slackalerts.Config) {
    cfg.WebhookURLs["marketing"] = "https://hooks.slack.com/services/YYYYYY"
})
```

The webhook to be used can be chosen using the `To` function.

```go
err := slackalerts.From(ctx).To("marketing").Message(ctx, "You have a new subscriber to the newsletter!")
```

### Using a custom webhooks

The `To` function also supports custom webhook URLs. Only pass trusted HTTP(S) URLs, not unvalidated user input.

```go
err := slackalerts.From(ctx).To("https://custom-url.com").Message(ctx, "You have a new subscriber to the newsletter!")
```

### Sending message to an alternative channel

You can send a message to a channel other than the default one for the webhook, by passing it to the `ToChannel` function.

```go
err := slackalerts.From(ctx).ToChannel("subscription_alerts").Message(ctx, "You have a new subscriber to the newsletter!")
```

> **Note**: Slack incoming webhooks created for modern Slack apps do not allow per-message channel overrides. The message will always be delivered to the channel the webhook was installed for, regardless of the value passed to `ToChannel`. This method only has an effect on legacy incoming webhooks. See the [Slack documentation](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/) for details. If you need per-channel routing, consider using separate webhook URLs with `To` or the Slack Web API (`chat.postMessage` with a bot token) instead.

## Queuing

By default, messages are sent by dispatching the job to the `default` queue.

Configure a durable queue connection and run `laravel queue:work` in production. Database queues need the application's queue tables created with `queue.CreateTables` in a migration. Without a database, Laravel defaults to the `sync` connection, which executes immediately and returns errors to the caller.

### Configuring the queue

In `.env` file, add

```dotenv
SLACK_ALERT_QUEUE=queue_name
```

### Changing the queue at runtime

You can queue the job to a different queue than the one defined in config by passing it to the `OnQueue` function.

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
```

Then configure the job in `bootstrap/app.go`:

```go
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

You can format your messages with Slack's markup. Learn how [in the Slack API docs](https://slack.com/help/articles/202288908-Format-your-messages).

```go
err := slackalerts.Message(ctx, "A message *with some bold statements* and _some italicized text_.")
```

Links are formatted differently in Slack than the classic markdown structure.

```go
err := slackalerts.Message(ctx, "<https://spatie.be|This is a link to our homepage>")
```

### Emoji's

You can use the same emoji codes as in Slack. This means custom emoji's are also supported.

```go
err := slackalerts.Message(ctx, ":smile: :custom-code:")
```

### Mentioning

You can use mentions to notify users and groups. Learn how [in the Slack API docs](https://api.slack.com/reference/surfaces/formatting#mentioning-users).

```go
err := slackalerts.Message(ctx, "A message that notifies <@USER_ID> and everyone else who is <!here>")
```

### Icon Change

You can change the icon that appears next to the display-name at the top of the message.

```go
err := slackalerts.From(ctx).WithIconURL("https://example.com/tiny-icon.jpg").Message(ctx, "Some message.")
```

> **Note**: Like the channel override, Slack incoming webhooks for modern Slack apps silently ignore `WithIconURL` and `WithIconEmoji`. The icon configured on the Slack app will be used instead. See the [Slack documentation](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/) for details.

### Display Name Change

You can change the Display-Name that appears next to the display-name at the top of the message.

```go
err := slackalerts.From(ctx).WithUsername("More Descriptive Name").Message(ctx, "Some message.")
```

> **Note**: Slack incoming webhooks for modern Slack apps silently ignore `WithUsername`. The username configured on the Slack app will be used instead. See the [Slack documentation](https://docs.slack.dev/messaging/sending-messages-using-incoming-webhooks/) for details.

### Synchronous Dispatch

By default, alerts are sent using jobs. Use the `Sync(true)` method to send alerts synchronously, ensuring notifications are dispatched immediately before continuing execution:

```go
err := slackalerts.From(ctx).Sync(true).Message(ctx, "Some message.")
```

`Sync(false)` restores normal queued dispatch.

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

Please see [CONTRIBUTING](https://github.com/spatie/.github/blob/main/CONTRIBUTING.md) for details.

## Security Vulnerabilities

Please review [our security policy](SECURITY.md) on how to report security vulnerabilities.

## Credits

- [Niels Vanpachtenbeke](https://github.com/Nielsvanpach)
- [Freek Van der Herten](https://github.com/freekmurze)
- [All Contributors](https://github.com/spatie/laravel-slack-alerts-go/graphs/contributors)

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.

## Alternatives

If you want to do more complex stuff with Block Kit in PHP, we suggest using [slack-php/slack-php-block-kit](https://github.com/slack-php/slack-php-block-kit). In Go, pass JSON-serializable blocks to `slackalerts.Blocks`.
