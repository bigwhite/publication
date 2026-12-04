---
title: Order Service Timeout Incident
tags: [incident, timeout, order]
---

# Order Service Timeout Incident

订单服务曾经因为下游依赖响应缓慢而出现请求堆积。

排查过程中发现，部分 RPC 调用没有设置合理的 timeout。
