---
title: Introduction
weight: 1
---

This package can quickly send alerts to Slack. You can use this to notify yourself of any noteworthy events happening in your app.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

Under the hood, a job is used to communicate with Slack. With a durable queue connection and a worker, this prevents your app from failing in case Slack is down. Laravel's `sync` connection executes immediately and returns errors to the caller.

Want to send alerts to Discord instead? Check out [laravel-discord-alerts](https://github.com/spatie/laravel-discord-alerts) for PHP.
