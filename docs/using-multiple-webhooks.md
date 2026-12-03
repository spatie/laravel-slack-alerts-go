---
title: Using multiple webhooks
weight: 5
---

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
