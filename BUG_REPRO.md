# Bug 是什么

JWT 生成没有校验 TTL 必须为正数，`TOKEN_TTL=0` 或负数时会签发已经过期或立即过期的 token；配置解析也没有回退到默认值。

# 如何触发

运行：

```bash
go test ./internal/pkg/auth -run TestGenerateTokenRejectsNonPositiveTTL
```

# 错误信息

```text
expected error for non-positive ttl
```
