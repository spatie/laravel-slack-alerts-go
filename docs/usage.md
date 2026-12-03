---
title: Usage
weight: 3
---

```go
err := slackalerts.Message(ctx, "You have a new subscriber to the newsletter!")
```

In a handler, pass its `*web.Request` as the context. From a job or listener, pass its `context.Context`. Always handle the returned error.
