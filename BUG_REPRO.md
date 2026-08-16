# Bug 是什么

空报名答案的 JSON 契约不稳定：`null` 会被反序列化成 nil map，`answersToJSON(nil)` 也会输出 `null`，而不是稳定的 `{}`。

# 如何触发

运行：

```bash
go test ./internal/model -run TestUnmarshalAnswersNullProducesEmptyMap -count=20
go test ./internal/service -run TestAnswersToJSONNeverEmitsNull -count=20
```

# 错误信息

```text
expected non-nil empty answers map, got map[string]interface {}(nil)
expected JSON object, got null
```
