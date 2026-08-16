# Bug 是什么

报名服务的多选题答案校验只接受 `[]string`，但 HTTP JSON 解码后传入的是 `[]any`；CSV 导出也只识别 `[]string`，导致 JSON 数组被当成字符串格式化。

# 如何触发

对带 `checkbox` 类型报名问题的活动提交如下 answers：

```json
{"diet":["vegan","gluten-free"]}
```

并运行：

```bash
go test ./internal/service -run 'TestRegistrationServiceAcceptsJSONCheckboxList|TestCSVServiceGeneratesQuestionColumns' -count=20
```

# 错误信息

```text
expected JSON checkbox list to be accepted, got invalid answers: diet must be an array
expected checkbox answer to be semicolon joined, got ... [vegan gluten-free]
```
