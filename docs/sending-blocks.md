---
title: Sending blocks
weight: 4
---

Slack supports rich formatting using [Block Kit](https://api.slack.com/block-kit). Send a set of blocks with `Blocks`:

```go
err := slackalerts.From(ctx).Blocks(ctx, []map[string]any{
    {"type": "section", "text": map[string]any{
        "type": "mrkdwn", "text": "You have a new subscriber!",
    }},
})
```
