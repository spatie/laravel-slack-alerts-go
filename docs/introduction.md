---
title: Introduction
weight: 1
---

This package can quickly send alerts to Slack. You can use this to notify yourself of any noteworthy events happening in your app.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

Under the hood, a Laravel Go job communicates with Slack. Use a durable queue connection and a worker to keep Slack outages out of your request. Laravel's `sync` connection executes immediately and returns errors to the caller.
