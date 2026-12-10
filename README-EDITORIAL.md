# KittyAPI 完整独立测试站（Editorial 皮肤）

日期：2026-11-27；来源：codex。

这是完整源码副本，不是纯前端样板：`backend/` 含原始 Go 后端、数据库迁移、资源和全部管理 API；`frontend/` 是同一版本前端合入全局 Editorial 皮肤的源码。基线和后端镜像见 `EDITORIAL-SOURCE.json`。保留根目录 LICENSE 及上游授权说明。

## 线上实例

- 域名：`https://test.kittyapi.xyz`。
- 用户端：`/dashboard`；管理端：`/admin/dashboard`；上游账号管理：`/admin/accounts`；用户管理：`/admin/users`；系统设置：`/admin/settings`。
- 管理员登录邮箱及测试站专用密码已单独交付到本机私有登录文件，不在此源码包中。若浏览器当前登录普通体验用户，需要先退出再登录管理员。
- 首次进入原生管理后台的运营合规承诺须由站点运营者本人阅读和确认，不能通过伪造确认数据来解除。
- 既有余额、用量、订单、订阅是初始展示数据，不等于真实入账；试运营前由运营者决定如何处理。

## 完整功能与外部配置的区别

注册、登录、个人设置、API 密钥 CRUD、管理 API 和各种协议网关均连接真实后端与独立数据库，没有演示接口接管。请求会按 Sub2API 自身鉴权、余额、分组与调度配置处理。

要真实调用模型：进入管理后台→账号管理，添加独立站使用的上游凭据，再绑定分组并创建密钥。没有真实上游时不能进行真实推理；没有复制正式站凭据，也未用真实推理消耗做验收。

要收款、发验证邮件或启用第三方 OAuth：在后台填写本测试域名对应的商户、SMTP、OAuth 配置。这些外部服务不会因为部署了源码就自动获得权限。最初用于演示外观、凭据为空的两个支付配置已经停用，避免冒充真实可支付渠道。

## kitty.7 管理入口兼容

此基线后端以 `admin` 鉴权，而原前端把系统设置与插件管理入口只展示给 `super_admin`。独立实例构建显式开启 `VITE_KITTY_LEGACY_ADMIN_SYSTEM_PAGES=1`，仅对这两个页面的路由与菜单做兼容；角色标识、后端权限、首次合规确认和敏感管理密钥等原有超级管理员限制均不改变。不启用该构建项时保留原前端行为。

## 构建

源码保留原项目 Dockerfile、多阶段构建及 deploy 定义；本包不含 node_modules、真实 .env、数据库或登录凭据。

```sh
cd frontend
pnpm install --frozen-lockfile
VITE_STUDIO_DEMO=0 VITE_KITTY_LEGACY_ADMIN_SYSTEM_PAGES=1 pnpm run build
cd ../backend
CGO_ENABLED=0 go build -tags embed -trimpath -o bin/sub2api ./cmd/server
```

前端输出应位于 `backend/internal/web/dist`，再执行 embed 构建，不能把 Go 后端单独重新编译成不带 UI 的版本。若发布为新正式版本，还需按仓库规范完成版本和标签流程；当前测试实例复用经过核对的 kitty.7 后端镜像，没有修改或重新发布正式站二进制。

## 运行与安全边界

服务器工作目录 `/opt/kitty-ui-preview`，四个 `kitty-ui-preview-*` 容器自动重启；PostgreSQL 与 Redis 仅接独立内部网络，无宿主端口。app 另接独立 `kitty-ui-test-egress` 网络用于访问管理员配置的上游；web 接既有入口网络，按 test 精确域名反代。初始安装 `/setup` 路径已关闭，`.env`、`.git` 不对外提供。

修改只限该独立实例；正式站应用、正式数据库和凭据未替换。回退独立站配置时，只替换本实例文件及容器，不把历史整份共享 Caddyfile 覆盖回去，不删除或停止正式站。
