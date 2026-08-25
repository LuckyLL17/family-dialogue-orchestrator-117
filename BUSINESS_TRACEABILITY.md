# 业务调用追踪

本表逐一说明每个生产 Go 文件为什么存在、从哪里进入、调用了哪些下游，以及承担了哪些真实业务规则。所有文件都属于浏览器工作台、HTTP API、持久化或后台任务的可达链路；项目不保留测试、占位或死代码。

| 文件 | 业务场景 | 生产入口 | 调用下游 | 关键规则/数据变化 |
|---|---|---|---|---|
| `api/api.go` | 统一 JSON 响应、错误分类、会话与家庭边界 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/auth_handler.go` | 注册、登录和会话查询 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/book_handler.go` | 年度回忆册生成、查询和 PDF 导出 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/family_handler.go` | 家庭、成员、偏好、动态和关系 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/response_handler.go` | 文字与音频回答、回答列表和撤回 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/router.go` | 路由与中间件组装，连接真实浏览器前端 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/stats_handler.go` | 统计和运行指标 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/task_handler.go` | 查询语音/年度任务状态 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `api/topic_handler.go` | 今日话题、生成、历史和重新讨论 API | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `cmd/server/main.go` | 组装服务依赖、启动 HTTP 与后台队列并优雅停机 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `config/config.go` | 读取服务地址、数据路径、任务轮询和限流配置 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/book.go` | 年度回忆册和来源条目对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/context.go` | 家庭动态、偏好和会话对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/enums.go` | 话题、回答和任务状态机枚举 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/errors.go` | 业务错误分类 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/family.go` | 家庭、成员和关系聚合对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/response.go` | 回答和语音资产对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/task.go` | 后台任务与重试对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/domain/topic.go` | 个性化话题与回顾对象 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/middleware/auth.go` | Bearer 会话校验与家庭访问边界 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/middleware/cors.go` | 浏览器跨源请求策略 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/middleware/logging.go` | HTTP 请求日志和延迟指标 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/middleware/ratelimit.go` | 请求窗口限流 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/audio.go` | 音频格式/大小校验、保存和转写任务入队 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/auth.go` | 注册、密码摘要、登录和会话过期规则 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/book.go` | 按确认回答聚合年度精选、关键词和来源追踪 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/context.go` | 偏好边界、动态和成员关系规则 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/family.go` | 家庭创建、成员生命周期和归属校验 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/response.go` | 家庭成员回答归属、更新版本和撤回 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/review.go` | 历史话题冷却窗口和重新讨论状态 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/stats.go` | 有效回答参与度、主题和月份统计 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/task.go` | 任务排队、领取、成功和退避重试 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/service/topic.go` | AI上下文生成、敏感过滤、主题冷却和日期幂等 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/books.go` | 年度册与来源条目访问 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/families.go` | 家庭上下文、成员、动态、偏好与关系访问 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/persistence.go` | JSON 文件加载和临时文件替换持久化 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/responses.go` | 回答唯一当前版本、撤回和语音资产访问 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/store.go` | 并发安全状态容器、快照和原子写入入口 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/tasks.go` | 后台队列待处理任务查询 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/topics.go` | 今日话题幂等查询和历史列表 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/store/users.go` | 用户、会话和认证数据访问 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `internal/worker/queue.go` | 后台任务轮询、转写执行和年度册生成 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/ai/local.go` | 未配置外部模型时的离线规则生成器 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/ai/parser.go` | 兼容 AI JSON 结构并校验候选话题 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/ai/prompt.go` | 把家庭关系和动态编排为 AI 输入上下文 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/clock/clock.go` | 日期、月份和年度口径工具 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/errors/errors.go` | 错误转换为稳定 HTTP 错误协议 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/export/markdown.go` | 从话题、成员和回答构建来源可追溯 Markdown | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/export/pdf.go` | 年度对话录的轻量 PDF 输出 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/id/id.go` | 用户、家庭、话题等领域对象 ID 生成 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/metrics/metrics.go` | 请求、话题、回答和任务失败指标 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |
| `pkg/password/password.go` | 密码摘要与登录比较 | 浏览器工作台或后台队列 | 领域服务、store 或 pkg 适配器 | 见对应实现和 API 冒烟流程 |

## 前端/API/后台关键路径

1. `web/app.js` 的注册与登录调用 `api/auth_handler.go`，进入 `service/auth.go`，通过 `store/users.go` 持久化用户和会话。
2. `web/app.js` 的家庭档案和成员表单调用 `api/family_handler.go`，进入 `service/family.go` 与 `service/context.go`，最终写入 `store/families.go`。
3. 今日话题页面调用 `api/topic_handler.go`，进入 `service/topic.go`、`pkg/ai/local.go` 和 `store/topics.go`，执行家庭上下文、敏感边界、主题冷却和日期幂等。
4. 回答表单调用 `api/response_handler.go`，进入 `service/response.go` 和 `store/responses.go`；浏览器录音再经过 `service/audio.go` 入队到 `service/task.go`，由 `internal/worker/queue.go` 处理。
5. 历史回顾调用 `api/topic_handler.go` 的 review/reopen 路径，进入 `service/review.go`，依据冷却窗口创建重新讨论话题。
6. 年度回忆册调用 `api/book_handler.go`，进入 `service/book.go`、`pkg/export/markdown.go` 与 `pkg/export/pdf.go`，只汇总确认且未撤回的回答。
7. 统计页面调用 `api/stats_handler.go`，进入 `service/stats.go`，由 `store/topics.go` 和 `store/responses.go` 提供实际统计数据。


## 新增业务链路登记（2026-08-24）

| `api/compare_handler.go` | 同主题跨时间回答比较的 HTTP 处理器 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `api/context_handler.go` | 话题引导、安全检查、家庭脉搏、七日计划和事件流处理器 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `api/insight_handler.go` | 对话洞察读取与刷新处理器 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/domain/catalog.go` | 话题模板、评分和回答比较领域对象 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/domain/event.go` | 事件、安全决策和成员覆盖领域对象 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/domain/guide.go` | 话题引导和家庭脉搏领域对象 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/domain/insight.go` | 对话洞察和多日计划领域对象 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/catalog.go` | 话题模板目录、家庭适配评分与解释 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/compare.go` | 同主题跨话题、跨年份回答对比 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/events.go` | 家庭事件流追加、查询和事件类型聚合 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/guide.go` | 按成员覆盖与安全边界生成话题引导 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/insight.go` | 从家庭脉搏和主题结构生成可行动洞察 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/plan.go` | 按家庭成员、主题冷却和敏感度编排多日计划 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/pulse.go` | 统计窗口内的参与覆盖、安静成员与主题温度 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/service/safety.go` | 禁忌词、成员档案和问题长度的安全决策 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/store/events.go` | 家庭事件流的持久化和最近查询 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `internal/store/insights.go` | 洞察、计划和话题引导的持久化访问 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `pkg/ai/client.go` | 离线 AI 客户端和 OpenAI 兼容聊天完成客户端 | 浏览器工作台或后台队列 | `cmd/server/main.go`、`api/router.go` 与对应领域服务 | 已接入真实 API 或启动链路 |
| `api/analysis_handler.go` | 家庭准备度、参与矩阵、邀请建议、年度策展和节律 API | 浏览器“家庭分析”工作台 | `cmd/server/main.go`、`api/router.go`、`internal/service/readiness.go`、`internal/service/participation.go`、`internal/service/curation.go` | 已接入真实 HTTP 路由并由前端调用 |
| `internal/domain/analysis.go` | 准备度、参与覆盖、年度策展和对话节律领域对象 | 家庭分析和年度回忆工作台 | `api/analysis_handler.go`、`internal/service/readiness.go`、`internal/service/participation.go`、`internal/service/curation.go` | 已被服务计算并序列化返回 |
| `internal/service/readiness.go` | 根据成员、关系、动态、边界和回答样本评估家庭对话准备度 | `GET /api/v1/readiness` | `cmd/server/main.go`、`api/api.go`、`api/router.go`、`api/analysis_handler.go` | 已接入 |
| `internal/service/participation.go` | 计算成员 × 话题参与矩阵、声音类型和温和邀请建议 | `GET /api/v1/participation/matrix`、`GET /api/v1/participation/invitations` | `cmd/server/main.go`、`api/api.go`、`api/router.go`、`api/analysis_handler.go` | 已接入 |
| `internal/service/curation.go` | 按月份、成员声音、主题弧线和活跃日期生成年度策展与对话节律 | `GET /api/v1/annual-book/curation`、`GET /api/v1/rhythm` | `cmd/server/main.go`、`api/api.go`、`api/router.go`、`api/analysis_handler.go` | 已接入 |
| `internal/store/query.go` | 通用持久化查询、集合筛选和单对象读取辅助 | 家庭、话题、回答、任务与洞察服务 | `internal/store/*.go` | 统一并发安全的查询与空结果处理，避免各存储模块重复遍历状态 |
| `pkg/jsonx/jsonx.go` | 面向 HTTP 的结构化 JSON 序列化与字段命名适配 | `api/*.go` | 标准库 `encoding/json` | 将领域对象稳定转换为浏览器使用的 snake_case JSON，并统一响应编码 |
