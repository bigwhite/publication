---
title: Go Timeout
tags: [go, timeout, context]
---

# Go Timeout

Go 服务调用下游 RPC 时，需要合理设置超时时间。

可以使用 `context.WithTimeout` 创建具有截止时间的 Context。

```go
ctx, cancel := context.WithTimeout(parent, 3*time.Second)
defer cancel()
```

超时控制可以避免下游调用无限期阻塞。
