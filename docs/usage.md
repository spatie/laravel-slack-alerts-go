---
title: Usage
weight: 3
---

To send a message to Slack, simply call `slackalerts.Message()` and pass it any message you want.

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

In a handler, pass its `*web.Request` as `ctx`. From a job or listener, pass its `context.Context`. The examples capture the error in `err`. Return or handle it in your application.
