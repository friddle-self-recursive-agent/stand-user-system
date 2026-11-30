# interfaces/ —— Interface 契约面说明

## user-directory v1（契约归 builtin，本仓 impl: ops）

- 权威契约对象：core_design `systems/builtin/user-system/interfaces/user-directory.yaml`（kind: Interface，`metadata.scope: builtin/user-system`）——**契约归 builtin-user-system 所有**，非全局独立注册面（core/scheme.yaml kind: Interface storage 口径）。
- 本仓不重复注册 Interface 对象；此处仅留存**契约本地副本说明**供读者对账（以 builtin 权威版为准）：

  ```yaml
  # 本地副本（只读参照，非权威）——Interface user-directory/v1
  version: v1
  semantics: "用户/群组目录查询与认证校验"
  ops:
    - {op: user-get, params: {uid}, idempotent: true}
    - {op: user-auth, params: {uid, password}, idempotent: true}
    - {op: user-search, params: {filter}, idempotent: true}
    - {op: group-get, params: {group}, idempotent: true}
    - {op: group-members, params: {group}, idempotent: true}
  ```

- 接入口径（2026-11-27 裁决）：外部接入=用 ops 实现同一契约——本仓 `system.yaml` `provides: {interface: user-directory, version: v1, impl: ops}`；ops 实现 ⊇ 契约 op 集（可多不可少，Lint 对账），实现见 `objects/connector-ops/connectops-ldap.yaml` WorkService.tools（双通道 cli|http）。
