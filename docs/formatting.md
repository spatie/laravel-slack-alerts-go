---
title: Formatting
weight: 7
---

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
