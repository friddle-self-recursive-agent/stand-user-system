# user Scope 开发指南

工作台使用 Scope `user`，宿主为 `stand-user-system`。cored 提供导航、Apply、权限和用户会话。工作台的用户、组、角色入口复用 `User/global`、`Group/global`、`Role/global`。角色授予通过用户直接绑定或用户所属组的角色实现。

## 初始化与适配器

首次配置选择接入已有系统或创建。LDAP、内置、已有 OIDC SSO 和实现 user-auth 的内部连接器可作为门户来源。飞书通讯录接入可和任一门户并用。LDAP 连接和凭据引用写在根 Scheme。飞书通讯录和 SSO 回调按各自接口声明凭据来源。

要从向导创建 LDAP 或 SSO，安装名为 `user-system-create-ldap` 或 `user-system-create-sso` 的全局 Template，使用 `spec.mold.installWorkflow` 指向 user scope 中的已注册部署工作流。向导通过现有手动运行入口发起安装并展示运行号。取得健康证据后再用「接入」选择新实例和首位管理员。部署模板持有镜像版本、网络与初始管理员引用。接入门户与部署工作流各自在原有权限和审批路径上执行。

新增能力先在 builtin 用户系统登记版本化 Interface 和 OpsProtocol，再实现相同操作语义。登记时验证调用参数、回执、鉴权、幂等、错误码和运行产物。外部目录和组的写入权限由 Provider 与实现声明，cored 的角色判定读取原有授权对象。

## 验收

在根 Scheme 的 `spec.runtime.userSystem` 声明门户、LDAP 连接和目录缓存时长。cored 启动时加载声明并在 Apply 后热更新。用户、组和角色绑定继续由 cored 本地对象维护。目录查询成功结果缓存在 cored 进程中，改动 Scheme 后重新读取。登录和改密每次都连接 LDAP。

用户管理员在「用户与组」执行「同步 LDAP 用户」。读取范围由 `ldap.userSyncFilter` 声明，省略时使用 `(uid=*)`，限 LDAP 用户容器的直接子条目。操作从目录重新读取分页结果，按 UID 和 `entryUUID` 建立本地 User。同步后在同一页选择用户并设置本地组和角色。既有同名本地账号保留原记录，已同步账号只更新显示名和邮箱。

- 工作台可从控制台切换，支持浏览用户、组和角色，现有对象可通过原编辑器查看或修改。
- 两种初始化路径及各自类型按实际实现显示。LDAP 门户只允许配置指定的认证路径，正确账号能回到站内目标，错误凭据无法建立会话。
- 测试角色直授、组继承及撤销，测试用户和组同名时的完整对象键解析。
- 按 Provider 分别验证修改密码、token 轮换和通讯录写入。测试账号、临时目录与飞书测试应用使用独立凭据。
