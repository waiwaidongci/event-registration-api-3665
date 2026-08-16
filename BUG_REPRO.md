# Bug 是什么

登录时 bcrypt 密码不匹配的错误被格式化成普通错误，没有保留 `ErrInvalidCredentials` 错误链，因此 handler 无法映射到 401。

# 如何触发

调用登录服务并传入正确用户名和错误密码：

```bash
go test ./internal/service -run TestAuthServiceLoginWrongPasswordReturnsKnownError -count=20
```

# 错误信息

```text
expected ErrInvalidCredentials, got bad password: crypto/bcrypt: hashedPassword is not the hash of the given password
```
