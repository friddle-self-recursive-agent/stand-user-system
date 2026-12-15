# LDAP Ops 双通道

| 操作 | 输入 | 目录行为 |
|---|---|---|
| `user-get` | uid | 查询指定用户 |
| `user-search` | filter | 用 RFC 4515 过滤器查询目录 |
| `group-search` | 无 | 分页读取组、稳定标识和直接成员 |
| `group-get`、`group-members` | group | 查询指定组和成员 |
| `user-auth` | uid、password | 每次实时执行用户绑定 |
| `password-change` | uid、password、newPassword | 经 TLS 执行用户自助改密 |

启用 LDAP 时，根 Scheme 的 `spec.runtime.userSystem.portal` 声明连接器。在 `ldap` 段声明目录地址和 Base DN 时，cored 使用本机 `ldap-cli`。声明 `gatewayURL` 和 `gatewayTokenRef` 时，经 HTTPS 调用独立网关。两个通道实现相同的 OpsInterface。写在 Scheme 里的凭据字段使用 `secret:` 引用。

cored 的 LDAP 目录缓存使用 `directoryCacheTTL`。本地用户、组和 cored 角色由本地对象维护。启用新的 Scheme 代次后，下一次查询重新读取数据。

独立网关的绑定与搜索契约使用隔离的 LDAP 测试目录验收，覆盖成功登录、拒绝错误密码和按 UID 查询。
