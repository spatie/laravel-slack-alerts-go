---
title: Sending blocks
weight: 4
---

Slack supports sending rich formatting using their [Block Kit](https://api.slack.com/block-kit) API, you can send a set of blocks using the `Blocks()` function:

```go
err := slackalerts.Blocks(ctx, []map[string]any{
    {"type": "section", "text": map[string]any{
        "type": "mrkdwn", "text": "You have a new subscriber to the newsletter!",
    }},
})
```
