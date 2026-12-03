---
title: Using multiple webhooks
weight: 5
---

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
