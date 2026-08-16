# 项目：小型活动报名系统API

从0做一个Go小型活动报名系统API，用Gin和PostgreSQL实现，分为管理员和普通用户。管理员可以创建活动、设置名额和报名截止时间、配置报名需要填写的问题、查看报名列表、导出CSV、手动取消报名；用户登录后可以查看开放报名的活动、填写信息提交报名、查看自己的报名记录。名额满了之后不能继续报名，活动截止后自动关闭报名。代码按Go企业分层组织：cmd/api/main.go、cmd/migrate、internal/config、internal/model、internal/repository、internal/service、internal/handler、internal/middleware、internal/router、internal/pkg、migrations。报名名额扣减必须使用事务和行锁防止超卖，CSV导出在service层生成，角色权限通过middleware统一控制。
