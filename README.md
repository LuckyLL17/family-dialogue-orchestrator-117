# 家常 · 家庭对话编排与年度口述史工作台

## 问题背景

家庭聚餐经常有“想聊天但不知道从哪里开始”的时刻。通用问题无法体现家庭成员之间的年龄差、关系、性格和近期变化，也不能把一次回答保存成下一次对话的上下文。本项目将家庭对话当作一条可持续的口述史流程：先建立家庭档案，再按边界生成话题，记录文字或语音回答，最后按来源整理年度回忆册。

## 目标用户

- 家庭创建者和聚餐组织者；
- 希望改善代际交流的家庭成员；
- 希望保存家庭故事、金句和共同记忆的成员。

## 领域术语

- **家庭上下文**：成员关系、代际角色、性格关键词、近期动态与话题偏好。
- **敏感度**：话题可能触及的私人程度，分为轻松、温暖、深入三级。
- **冷却窗口**：同一主题再次出现前必须等待的时间范围。
- **回答确认**：纳入统计和年度回忆册的有效回答状态。
- **来源追踪**：年度回忆册的每条精选都关联原始话题和成员回答。

## 核心流程

1. 注册并登录，创建家庭空间。
2. 录入家庭成员、称呼、角色、年龄、性格关键词和家庭动态。
3. 设置语气、最高敏感度、冷却天数和禁忌主题。
4. 生成当天唯一话题；规则会过滤敏感词、近期重复主题，并保证同一天幂等。
5. 成员提交文字回答，或使用浏览器 `MediaRecorder` 上传 WebM/WAV 音频。
6. 后台队列处理语音转写任务，并保留排队、处理中、成功、失败和重试状态。
7. 回顾离开冷却窗口的话题，重新发起讨论。
8. 生成年度对话录，按月份整理精选、金句和主题关键词，支持 PDF 导出。

## 模块说明

- `internal/domain`：家庭、成员、关系、动态、话题、回答、语音资产、年度册、任务和统计模型。
- `internal/store`：基于 JSON 文件的并发安全持久化，提供聚合读取、幂等查询和原子写入。
- `internal/service`：认证、家庭档案、话题编排、模板目录、历史回顾、回答、语音、任务、年度册、统计、脉搏、计划、洞察、安全和跨时间比较业务规则。
- `internal/worker`：后台任务轮询、领取、执行、退避重试和完成状态推进。
- `api`：认证、家庭、话题、引导、安全、脉搏、计划、洞察、事件、回答、跨时间比较、年度册、任务和统计 HTTP API。
- `internal/middleware`：CORS、结构化请求日志、限流和会话认证。
- `pkg/ai`：上下文提示词和离线规则生成器；可继续替换为 OpenAI 兼容适配器。
- `pkg/export`：Markdown 来源整理和轻量 PDF 导出。
- `web`：真实浏览器工作台，包含登录、今日话题、话题引导、家庭档案、成员维护、历史回顾、跨时间比较、年度回忆册、统计、家庭脉搏、七日计划、洞察和事件流视图。

## API

认证：

- `POST /api/v1/auth/register`
- `POST /api/v1/auth/login`
- `GET /api/v1/session`

家庭上下文：

- `POST/GET/PUT /api/v1/family`
- `GET/POST /api/v1/family/members`
- `PUT/DELETE /api/v1/family/members/:id`
- `GET/PUT /api/v1/family/preferences`
- `GET/POST /api/v1/family/dynamics`
- `POST /api/v1/family/relationships`

对话流程：

- `POST /api/v1/topics/generate`
- `GET /api/v1/topics/today`
- `GET /api/v1/topics`
- `GET /api/v1/topics/:id/guide`
- `POST /api/v1/topics/safety`
- `GET /api/v1/topics/:id/compare`
- `GET /api/v1/compare?theme=主题`
- `GET /api/v1/topics/review`
- `POST /api/v1/topics/:id/reopen`
- `GET/POST /api/v1/topics/:id/responses`
- `POST /api/v1/topics/:id/audio`
- `DELETE /api/v1/responses/:id`

年度与运维：

- `GET/POST /api/v1/annual-book`
- `POST /api/v1/annual-book/generate`
- `GET /api/v1/annual-book/export`
- `GET /api/v1/stats`
- `GET /api/v1/pulse`
- `GET /api/v1/plan`
- `POST /api/v1/plan/generate`
- `GET /api/v1/insights`
- `POST /api/v1/insights/refresh`
- `GET /api/v1/events`
- `GET /api/v1/tasks/:id`
- `GET /healthz`

## 配置项

| 环境变量 | 默认值 | 说明 |
|---|---|---|
| `FAMILY_ADDR` | `:8090` | HTTP 监听地址 |
| `FAMILY_DATA` | `./data/family.json` | JSON 持久化文件 |
| `FAMILY_AUDIO` | `./data/audio` | 语音资产目录 |
| `FAMILY_TOKEN_TTL_HOURS` | `72` | 会话有效期 |
| `FAMILY_DAILY_HOUR` | `18` | 每日话题调度语义配置 |
| `FAMILY_WORKER_INTERVAL_SECONDS` | `3` | 后台任务轮询周期 |
| `FAMILY_RATE_LIMIT` | `120` | 每分钟请求上限 |

## 启动方式

环境要求：Go 1.22 或更高版本。

```bash
cd /Users/tog_11/code/我的go/30个/family-dialogue-orchestrator-117
go build -o family-dialogue ./cmd/server
./family-dialogue
```

浏览器打开 `http://127.0.0.1:8090/`。前端源文件位于 `web/index.html`、`web/app.css` 和 `web/app.js`，服务端通过 `/` 和 `/assets/` 提供静态资源。

## 端到端冒烟步骤

```bash
# 1. 服务健康检查
curl http://127.0.0.1:8090/healthz

# 2. 注册
curl -X POST http://127.0.0.1:8090/api/v1/auth/register \
  -H 'Content-Type: application/json' \
  -d '{"email":"family@example.com","name":"家庭发起人","password":"secret123"}'

# 3. 登录，取得 token
curl -X POST http://127.0.0.1:8090/api/v1/auth/login \
  -H 'Content-Type: application/json' \
  -d '{"email":"family@example.com","password":"secret123"}'

# 4. 使用 Bearer token 创建家庭
curl -X POST http://127.0.0.1:8090/api/v1/family \
  -H "Authorization: Bearer <TOKEN>" \
  -H 'Content-Type: application/json' \
  -d '{"name":"周日晚餐","motto":"先吃饭，慢慢说"}'

# 5. 添加成员并生成今日话题
curl -X POST http://127.0.0.1:8090/api/v1/family/members \
  -H "Authorization: Bearer <TOKEN>" \
  -H 'Content-Type: application/json' \
  -d '{"name":"林爸爸","call_name":"爸","age":62,"role":"爸爸","occupation":"工程师","generation":1,"traits":["爱讲故事","慢热"]}'
curl -X POST http://127.0.0.1:8090/api/v1/topics/generate \
  -H "Authorization: Bearer <TOKEN>" -H 'Content-Type: application/json' -d '{}'

# 6. 提交回答、生成年度册、查看统计
curl -X POST http://127.0.0.1:8090/api/v1/topics/<TOPIC_ID>/responses \
  -H "Authorization: Bearer <TOKEN>" -H 'Content-Type: application/json' \
  -d '{"member_id":"<MEMBER_ID>","text":"我想到的是我们第一次一起搬家的那个下午。"}'
curl -X POST http://127.0.0.1:8090/api/v1/annual-book/generate -H "Authorization: Bearer <TOKEN>" -H 'Content-Type: application/json' -d '{}'
curl http://127.0.0.1:8090/api/v1/stats -H "Authorization: Bearer <TOKEN>"
```

## 验收结果口径

项目保持零测试文件；`go test ./...` 仅用于确认所有包可编译且没有测试构件。有效 Go 代码行数以项目守卫的去注释、去空行统计为准，并且必须能从前端/API/后台任务追踪到真实调用链。
