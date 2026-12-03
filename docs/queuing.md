---
title: Queuing
weight: 6
---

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
