# connectops-ldap 逐 op 通道决策表（cli|http）

对照依据：`objects/connector-ops/connectops-ldap.yaml` WorkService.tools op 集 ⊇ `interfaces/user-directory` 契约；实现 `connectors/ldap/cli.go`（cli 通道）与 `http.go`（http 通道），入口分别为 `cmd/ldap-cli` 和 `cmd/ldap-http`。默认通道声明：ConnectorOps `config.mode`（当前 cli，stand-user-system#4 拆独立 pod 后切 http，零代码改动——connector.md 规则 11）。

## op 清单与实现对照

| op | 声明 params | cli 通道实现（ldap-utils） | http 通道实现 | 状态 | 实测验证 |
|---|---|---|---|---|---|
| `user-get` | uid | `ldapsearch` admin bind，filter `(uid=<uid>)` @ users OU | POST /ops/user-get | ✅ 已实现 | 2026-12-05 实测 ok（friddle.l） |
| `user-auth` | uid, password | `ldapwhoami` **user bind**（退出码 0 ⇔ 通过；密码仅经参数） | POST /ops/user-auth | ✅ 已实现 | 2026-12-05 实测 ok（friddle.l/<ldap-pass 已脱敏>；错误密码 → authenticated:false） |
| `user-search` | filter | `ldapsearch` admin bind，RFC4515 filter 直传（含校验防注） | POST /ops/user-search | ✅ 已实现 | 2026-12-05 实测 ok（(uid=friddle.l)） |
| `group-get` | group | `ldapsearch` admin bind，`(cn=<group>)` @ groups OU | POST /ops/group-get | ✅ 已实现 | 2026-12-05 实测 ok（developer） |
| `group-members` | group | `ldapsearch` admin bind，`(cn=<group>)` 取 member 属性 | POST /ops/group-members | ✅ 已实现 | 2026-12-05 实测 ok（developer 组 21 成员） |

未声明 op（不在契约与 tools 内，调用即 fail-closed 报错）：`role-get`/`role-bind` 等 role 管理类——本 LDAP 目录无 role 对象类（posixGroup 即角色承载），不存在对应 op；`user-bind`（平台账号↔外部身份绑定）属 `connectops-feishu`（feishu 通道）与本系统数据面 user-binding 实体，不归本 connector。bind 管理类（目录写操作 ldapmodify）仅运维手工，不进 op 面（只读原则，tools.rollback policy=never/只读）。

## cli|http 决策

| op | 默认 | 将来 http 条件 | 理由 |
|---|---|---|---|
| 全部 5 op | **cli** | stand-user-system#4 拆独立 pod、部署 LDAP REST 网关后 | #4 之前 http 网关（ldap-sync-proxy）不存在，强行 http 即连接错误；cli 通道仅依赖本机 ldap-utils，开发/运维/部署侧统一可用 |
| `user-auth` | cli（缺省部署） | #4 后切 http（更低延迟、免本机依赖） | core/scheme User.auth.tokenRefs `connector:connectops-ldap:user-auth` 可经 cli 信封（binary 键）或 HTTP 网关（baseURL 和 tokenRef）执行 |
| 其余只读 4 op | cli | #4 后切 http | 无状态只读，双通道语义等价，切换零代码 |

决策基线：当前（#4 未落地）**全部 op 默认 cli**；#4 独立 pod 上线后运行时整体切 `config.mode: http`，cli 保留为运维会话通道。凭据纪律两通道一致：Provider secret 引用注入，零明文零日志。


独立网关的 HTTP 认证和搜索契约可用真实 LDAP 后端在本机验证。已部署网关通过 `LDAP_HTTP_INTEGRATION=1` 启用契约测试，读取 `LDAP_HTTP_URL`、`LDAP_HTTP_TOKEN`、`LDAP_TEST_UID` 与 `LDAP_TEST_PASS`。测试覆盖正确密码、拒绝错误密码和按 UID 搜索。
