# family-dialogue-orchestrator-117

基于 Go 实现的家常 · 家庭对话编排与年度口述史工作台 Web 项目，一款后端服务，家庭聚餐经常有“想聊天但不知道从哪里开始”的时刻，通用问题无法体现家庭成员之间的年龄差、关系、性格和近期变化，也不能把一次回答保存成下一次对话的上下文，本项目将家庭对话当作一条可持续的口述史流程：先建立家庭档案，再按边界生成话题，记录文字或语音回答，最后按来源整理年度回忆册。

项目源代码、依赖描述和评测专用 Docker 文件共同构成自包含任务；不依赖本机预编译二进制。

## 标准构建、运行和测试命令

```bash
go build ./...
go run ./cmd/server
go test ./...
```
## 评测容器

评测专用 Dockerfile 为 `benzhi.Dockerfile`，构建脚本为 `build_benzhi_docker.sh`。

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh my-go-task linux/arm64
./build_benzhi_docker.sh my-go-task linux/amd64
docker run -it my-go-task:latest
```
