<div align="center">

<img src="./web/public/logo.png" alt="ReX API" width="120" />

# ReX API

**统一多家上游的 AI 网关 · 分组倍率 · 订阅套餐 · 下游分发**

把 OpenAI / Anthropic / Gemini / xAI / DeepSeek 等上游统一成一个 OpenAI 兼容接口，
并在此之上叠加分组路由、分级计费、订阅与分销能力。

<p>
  <a href="https://ai.j1ao.vip"><img src="https://img.shields.io/badge/site-ai.j1ao.vip-1f4fd8" alt="site"></a>
  <a href="https://docs.j1ao.vip"><img src="https://img.shields.io/badge/docs-docs.j1ao.vip-3ea4ec" alt="docs"></a>
  <a href="./LICENSE"><img src="https://img.shields.io/badge/license-AGPL--3.0-brightgreen" alt="license"></a>
  <img src="https://img.shields.io/badge/go-1.25-00ADD8" alt="go">
  <img src="https://img.shields.io/badge/React-19-61DAFB" alt="react">
</p>

</div>

---

## 目录

- [这是什么](#这是什么)
- [站点与社区](#站点与社区)
- [核心能力](#核心能力)
- [计费体系](#计费体系)
- [路由与容灾](#路由与容灾)
- [可观测性](#可观测性)
- [快速开始](#快速开始)
- [关键环境变量](#关键环境变量)
- [本地开发](#本地开发)
- [构建与发布](#构建与发布)
- [目录结构](#目录结构)
- [与上游的差异](#与上游的差异)
- [许可](#许可)

---

## 这是什么

ReX API 是一个**自运营的 AI API 聚合网关**。它做的事情可以拆成三层：

| 层 | 解决的问题 |
|---|---|
| **接入层** | 上游几十家供应商、几十种协议格式，客户端只想对接一套 SDK |
| **计费层** | 同一个模型在不同分组要卖不同价，还要支持按次、按 Token、缓存分档、订阅 |
| **运营层** | 故障自动切换上游、下游分销、额度与套餐、健康度与用量透明化 |

本项目 fork 自 [QuantumNous/new-api](https://github.com/QuantumNous/new-api)（AGPL-3.0），
在**前端交互、计费模型、多上游运营能力**上做了较大改造。上游的版权声明、`NOTICE`
与第三方许可清单全部保留。

**适合谁**：需要把多家上游整合成单一入口、并对不同客群做差异化定价的运营者。
**不适合谁**：只想要一个模型代理、不需要分组与计费的场景 —— 直接用上游官方接口更省事。

---

## 站点与社区

| 入口 | 地址 |
|---|---|
| 站点 | **https://ai.j1ao.vip** |
| 使用文档 | https://docs.j1ao.vip |
| 模型广场 | https://ai.j1ao.vip/pricing |
| 分组状态 | https://ai.j1ao.vip/status |
| QQ 群 | **1014805259** |

---

## 核心能力

| 能力 | 说明 |
|---|---|
| **统一接入** | OpenAI / Anthropic / Gemini / xAI / DeepSeek 等，统一 `/v1/chat/completions`、`/v1/responses`、`/v1/messages` |
| **渠道与分组** | 一个分组可挂多条渠道，按优先级 + 权重路由，失败自动重试与跨渠道降级 |
| **倍率体系** | 全局模型倍率 + 分组倍率 + 分组级模型覆盖（比率 / 固定价 / 缓存价） |
| **计费** | 按 Token（含缓存读写分档）、按次、或表达式分时计价；支持订阅套餐、余额、兑换码 |
| **下游分发** | 给指定用户单独设定各分组倍率，生成专属分组标识 |
| **健康度镜像** | 定期拉取上游 `perf-metrics`，按上游分组映射成本站分组的健康数据 |
| **可观测** | 使用日志、审计日志、分组状态页、模型广场、用量统计 |
| **其他** | 邀请返利、充值渠道、降智检测样例画廊 |

---

## 计费体系

计费是本项目与上游差异最大的地方，值得单独说明。

### 三种计价方式

| 方式 | 适用场景 | 配置键 |
|---|---|---|
| **按 Token** | 常规对话模型 | `ModelRatio` × `CompletionRatio` × 分组倍率 |
| **按次** | 图片生成、固定成本任务 | `ModelPrice`（每次请求的美元价） |
| **表达式** | 分时电价、阶梯价、缓存分档 | `billing_expr` + `billing_mode=tiered_expr` |

**展示价换算**（1 ratio = $2 / 1M tokens）：

```
按 Token：$/1M 输入 = model_ratio × 2 × groupRatio
按次：    $/次     = model_price × groupRatio
表达式：  $/1M    = billing_expr 输入系数 × groupRatio
```

### 分组的三个层级

```
全局 model_ratio            ← 模型的基础倍率
  └─ group_ratio            ← 分组倍率（如 0.03 / 0.08 / 1.0）
       └─ group_model_ratio ← 分组级模型覆盖：同一模型在 A 组卖 0.08，B 组卖 0.4
```

三者相乘得到最终售价。`group_model_ratio` 是**在分组维度覆盖某个模型**的手段，
适合「同一个模型，不同客群不同价」。配套还有 `group_model_completion_ratio`
与 `group_model_cache_ratio`，分别覆盖输出倍率与缓存倍率。

### 两个容易踩的坑

1. **生效的分组倍率键是 `group_ratio_setting.group_ratio`**，不是 `GroupRatio`。
   后者是展示用的镜像，改它运行时毫无效果。
2. **`billing_expr` 是模型级全局的**，没有分组参数。同一模型在两个分组要不同价时，
   必须改用 `group_model_ratio` 做分组覆盖，不能靠表达式。

---

## 路由与容灾

```
请求 → 分组 → [优先级 100] 渠道 A (权重 50)  ┐
                         渠道 B (权重 50)  ┘ → 失败重试 → [优先级 50] 渠道 C
```

- **优先级**：数值大的先试，全部失败才降到下一档
- **同优先级内按权重随机**：50/50 就是各一半流量，长期收敛，小样本会有波动
- **失败自动降级**：某个上游报错/超时，请求会重试到同组的下一个渠道

> 一个实践教训：如果某一档只有一个渠道，且它很慢但不报错，**降级永远不会触发**。
> 想改善响应时间，要把快的上游提到同优先级做分流，而不是指望失败降级。

---

## 可观测性

| 看板 | 路径 | 数据来源 |
|---|---|---|
| 模型广场 | `/pricing` | 实时定价配置 |
| 分组状态 | `/status` | 上游镜像 + 自探查兜底 |
| 使用日志 | `/usage-logs` | 逐条请求记录 |
| 审计日志 | 设置内 | 管理操作流水 |

**健康度优先走镜像**：多数分组的上游本身提供 `perf-metrics`，直接映射即可，
不必再花真金白银去每 5 分钟探一次。只有**上游没有镜像的渠道**才需要自探查。

---

## 快速开始

```bash
cp .env.example .env      # 按需填写
docker compose up -d
```

默认监听 `3000`，首次启动后访问 `/` 完成初始化。

---

## 关键环境变量

| 变量 | 作用 | 备注 |
|---|---|---|
| `SQL_DSN` | MySQL 连接串 | 必填 |
| `REDIS_CONN_STRING` | Redis 连接串 | 强烈建议：会话、限流、缓存 |
| `SESSION_SECRET` | 会话签名密钥 | **必须固定**，长度 ≥ 32。不设则每次启动随机生成，重启后所有登录态失效 |
| `SESSION_COOKIE_SECURE` | 仅 HTTPS 下发 Cookie | 配合下面的 URL 使用 |
| `SESSION_COOKIE_TRUSTED_URL` | 允许的站点 origin | 如 `https://ai.example.com` |
| `TRUSTED_PROXIES` | 可信反代网段 | 反代后取真实 IP 用 |
| `SYNC_FREQUENCY` | 配置/渠道缓存刷新间隔（秒） | 默认 60 |

> **踩过的坑**：只设 `SESSION_COOKIE_SECURE=true` 而不设 `SESSION_COOKIE_TRUSTED_URL`，
> 进程会直接启动失败并反复重启。

---

## 本地开发

### 后端

```bash
go build ./...
go run main.go
```

`relaykit/` 是独立的 Go module，改动它必须单独验证：

```bash
cd relaykit && GOWORK=off go build ./...
```

### 前端

```bash
cd web
bun install
bun run dev        # rsbuild dev server
bun run build
```

> 本项目使用 **bun** 作为包管理器。用 npm 安装可能因锁文件版本差异导致构建失败。

前端脚本：`bun run typecheck` / `bun run test`（vitest）/ `bun run lint`（oxlint）。
提交前建议全部跑一遍。

### 数据库兼容性

代码必须同时兼容 **SQLite / MySQL ≥ 5.7.8 / PostgreSQL ≥ 9.6**。
任何涉及模型、迁移、原生 SQL 的改动，都要在三种数据库上跑过再提交。

---

## 构建与发布

- **CI**：GitHub Actions（`.github/workflows/ci.yml`）
- **镜像**：push 到 `main` / `deploy` 分支自动触发构建，推送到 GHCR，
  标签为**提交短 SHA（7 位）**、`latest` 与分支名
- **生产部署**：拉取新镜像后重建容器即可

```bash
docker pull ghcr.io/onesoft-j1ao/rex-api:<7位短SHA>
```

> 本机 `docker build` 非常耗磁盘，构建统一放在 CI 跑，服务器只做 `docker pull`。

会话由 `SESSION_SECRET` + Redis 保证跨重启存活，重启容器不会把用户踢下线。

---

## 目录结构

```
controller/    HTTP 处理与业务编排
relay/         上游协议转换与转发
  ├─ channel/  各上游适配器
  └─ helper/   计费与请求校验
service/       业务逻辑（会话、计费、健康度、任务）
model/         数据模型与持久化
setting/       运行时配置（可热加载）
router/        路由注册
middleware/    鉴权、限流、分发
web/           前端（React 19 + TanStack Router + Tailwind v4）
relaykit/      独立 module：协议 DTO 与转换
pkg/           通用包（perf_metrics、billingexpr、jsplugin 等）
docs/          开发文档
```

---

## 与上游的差异

| 维度 | 上游 | 本项目 |
|---|---|---|
| **前端** | 传统布局 | React 19 + TanStack Router + Tailwind v4 + shadcn；移动端卡片式列表；旧版 WebView（Chrome < 80）颜色回退 |
| **计费** | 全局倍率 | 分组倍率 + 分组级模型覆盖 + 订阅套餐 + 下游分销倍率 |
| **计费表达式** | 无 | `billing_expr` 支持分时/阶梯/缓存分档 |
| **健康度** | 自探查 | 上游镜像优先，按上游分组区分，避免多分组共用同一份数据 |
| **运营** | 基础 | 公告与页脚模块化、用量统计 |

---

## 许可

**AGPL-3.0**。原始版权归 QuantumNous 与 contributors 所有，见 `LICENSE`、`NOTICE`、
`THIRD-PARTY-LICENSES.md`。

本仓库的修改同样以 AGPL-3.0 发布，并在界面保留上游项目链接。

---

<div align="center">
<sub>ReX API · 由 Onesoft 维护</sub>
</div>
