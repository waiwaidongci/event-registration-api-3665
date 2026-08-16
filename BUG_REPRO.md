# Bug 是什么

活动开放状态没有把 `start_time` 纳入判断。创建接口允许 `start_time` 早于当前时间，开放列表查询也只过滤 `deadline`，已经开场的活动仍会出现在开放报名列表中。

# 如何触发

创建一个 `start_time` 为过去、`deadline` 为未来的活动，或运行：

```bash
go test ./internal/service -run TestEventServiceCreateRejectsStartedEvent
```

# 错误信息

```text
expected ErrEventAlreadyStarted, got <nil>
```
