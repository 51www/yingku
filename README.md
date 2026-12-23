# 影库

影库是一个面向个人使用的私有影音媒体库：聚合网盘、WebDAV 与本地存储中的影视资源，自动刮削元信息，以海报墙与剧集专辑的方式浏览、选集和播放。

## 主要能力

- **媒体库首页**：海报墙、Hero 推荐、继续观看、类型/排序/搜索
- **剧集专辑**：同剧多集自动聚合，展示封面、简介、季集选集，点击选集播放
- **元信息刮削**：TMDB 自动匹配，支持待整理与手动改绑；剧集详情补充豆瓣评分、类型、导演、主演与简介
- **沉浸式播放器**：自研控制栏、进度记忆、字幕自动获取与轨道切换、自动播放下一集
- **单集片头片尾**：播放器内按集标记、应用到整季、跳过提示
- **弹幕**：LogVar / 弹弹Play 协议自动匹配并加载，canvas 渲染，支持透明度/字号/速度/行数/显示区域/屏蔽词，超密自动丢弃避免遮挡
- **多存储接入**：115、夸克、PikPak、123、WoPan、139、光鸭、OneDrive、Google Drive、WebDAV、本地存储等（沿用原后端能力）

## 目录结构

```text
backend/         Go 后端（API、媒体代理、网盘/扫描/刮削增强）
frontend/        前端源码（Vite + React 19 + TypeScript + ArtPlayer）
demo/            UI 视觉样张（静态页面，可直接打开）
docs/            需求、UI 规范、里程碑、开发基线与进度
scripts/ tests/  构建脚本与契约/部署测试
```

## 本地运行

需要 Go 1.27.3、Node.js 24.22.1（依赖已在 `backend/vendor/` 与各 `package-lock.json` 固定）。

```bash
# 后端（默认读取 backend/config.yaml，示例见 backend/config.example.yaml）
cd backend && go run ./cmd/server

# 前端开发（/api、/admin/api、/p 代理到后端）
cd web && npm ci && BACKEND_PORT=9192 npm run dev
```

本地开发时后端配置 `server.listen: "127.0.0.1:9192"`，打开 `http://localhost:9191`。首次启动在页面创建管理员账号，在后台「存储」中添加网盘/WebDAV，等待扫盘与刮削完成后即可在海报墙浏览。

## 配置

- 启动级配置：`backend/config.yaml`（参考 `backend/config.example.yaml`），其中 `enhance.enabled` 为影库增强总开关。
- 运行期增强配置：访问 `/wall/manage`（管理员）配置 TMDB Key、LogVar 地址/Token；接口为 `/admin/api/enh/settings`，密钥只写不读。
- 数据库沿用数据目录下的单一 SQLite 文件（WAL + busy_timeout），增强数据存放在 `enh_*` 表。

## 文档

- [需求与背景](docs/背景说明.md)
- [UI 风格规范](docs/UI风格规范.md)
- [里程碑与验收标准](docs/里程碑与验收标准.md)
- [开发基线](docs/开发基线.md)
- [实施进度](docs/实施进度.md)

## 说明

- 本项目仅面向个人私有部署，请遵守所在地法律法规，仅管理自己拥有合法权利的内容。
- 项目基于 MIT License 开源，界面与文档中的项目名称统一为「影库」。