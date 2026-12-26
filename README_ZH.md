# 星屿 · Starisle

[CI](https://github.com/BZYA-Community/WebsiteCore/actions/workflows/ci.yml) · [English](README.md) · [文档索引](docs/README.md) · [安全问题反馈](SECURITY.md)

星屿是面向 AI 原生青少年的自托管论坛。WebsiteCore 在 [paopao-ce](https://github.com/rocboss/paopao-ce) 的基础上开发，用 Go 和 Gin 提供 API，并在同一服务中托管 Vue 3 客户端。两套客户端共用 PostgreSQL、Redis 和服务端权限规则。

## 选择客户端

| 客户端 | 主要功能 | 构建产物 |
| --- | --- | --- |
| [web/](web/README.md)（默认） | 论坛、项目、专栏、课程、私信、系统配置和运维工具 | `web/dist/` |
| [starisle/](starisle/README.md)（可选） | 社区推荐、项目与论文协作、学习进度、活动、积分兑换和审核工作台 | `starisle/service-dist/` |

两个目录各有一份 Yarn 锁文件。构建时选择其中一套前端嵌入服务。[星屿集成指南](docs/starisle.md) 介绍了共享代码、权限和浏览器验证流程。

## 本地启动

准备 Go 1.26.6 或更高版本、Node.js 22.x（至少 22.12）、Corepack、GNU Make 和 Docker Compose。以下命令从仓库根目录运行。已有实例请参阅[升级步骤](docs/deploy/production.md#upgrades)。

```sh
corepack enable
make deps-up
cp config.yaml.sample config.yaml
openssl rand -hex 24
```

迁移前，编辑 `config.yaml` 中已有的配置项。

- 把生成的随机值填入 `JWT.Secret`，迁移和启动都需要它。
- 本机测试时将 `WebServer.HttpIp` 设为 `127.0.0.1`。
- 使用[开发环境](docker-compose.dev.yml)的 Meilisearch 时将 `Meili.ApiKey` 设为 `paopao-meilisearch`。也可从 `Features.Default` 移除 `Meili`，改用 PostgreSQL 搜索。
- 需要运维账号时，设置 `Operator.Username` 和 6–16 个字符的初始密码。若要跳过初始化，将 `Operator.Username` 设为 `""`。即使密码留空，服务仍会把同名已有账号设为运维。

```sh
make migrate
yarn --cwd web install --frozen-lockfile
make build-web
make run TAGS='embed'
```

访问 <http://127.0.0.1:8008/>。如需运行星屿客户端，将上面的最后三条命令换成[星屿构建步骤](docs/INSTALL.md#starisle-client)。热更新、测试账号及常见问题见[本地开发指南](docs/deploy/local.md)。

## 发帖测试前

- **账号验证**　密码注册默认验证邮箱，样例未配置发送凭据。通过 GitHub 或 Codeberg 注册的新用户需验证手机号。详见[账号配置](docs/deploy/configuration.md)和[短信指南](docs/deploy/sms.md)。
- **身份与私信**　权限组按操作授权，运维身份独立于权限组。私信双方至少有一方须为可信联系人。
- **内容审核**　样例中 `ai_moderation.publications: queue` 且 `conversations: true`。作品和纳入审核的讨论会保持待审，后台不会启动模型处理任务。测试公开发布前请先选择[审核方式](docs/deploy/ai-moderation.md)。
- **存储与搜索**　默认用 LocalOSS 保存上传文件，也可选 AliOSS 私有媒体和课程签名直传。Meilisearch 为可选服务，帖子搜索会检查审核状态和可见性。

## 开发与部署

- [开发指南](docs/development.md)介绍 Gin 路由、授权、迁移、前端检查和测试。[CI 说明](docs/ci-cd.md)列出了拉取请求的自动检查。
- [安装指南](docs/INSTALL.md)介绍两种二进制构建和 [OpenAPI 已覆盖的接口](docs/openapi/openapi.json)。[部署手册](docs/deploy/README.md)涵盖配置、备份和上线检查。
- 更多资料见[文档索引](docs/README.md)和[变更记录](docs/CHANGELOG.md)。

本项目使用 [MIT 许可证](LICENSE)。感谢上游 [paopao-ce](https://github.com/rocboss/paopao-ce) 的贡献者。
