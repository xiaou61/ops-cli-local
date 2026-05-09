# 运维 CLI 智能助手

这是一个本地优先的跨平台运维 CLI 助手。第一版不依赖 AI：它会从本地命令知识库中匹配自然语言输入，生成命令、展示解释和风险等级，并在确认后执行。

## 当前能力

- `ask`: 根据自然语言生成命令
- `list`: 查看本地知识库命令
- `explain`: 查看指定命令的解释
- `version`: 查看版本

## 示例

```powershell
go run ./cmd/ops ask "查看 8080 端口占用" --platform windows
go run ./cmd/ops ask "查看 8080 端口占用" --platform linux
go run ./cmd/ops list
go run ./cmd/ops explain windows-port-process
```

执行命令需要显式加 `--run`，默认仍会二次确认：

```powershell
go run ./cmd/ops ask "查看 8080 端口占用" --run
```

## 构建

```powershell
go build -o bin/ops.exe ./cmd/ops
.\bin\ops.exe ask "查看 8080 端口占用"
```

当前默认读取工作目录下的 `catalog/commands.json`。如果把二进制复制到其他目录，需要同时带上知识库文件，或通过 `--catalog <path>` 指定。

## 后续路线

1. 接入本地 AI Provider，例如 Ollama。
2. 增加远程自部署服务，统一知识库、模型和审计日志。
3. 增加插件包：Docker、Kubernetes、Nginx、MySQL、Windows 服务等。
4. 增加团队策略：高危命令拦截、审批、执行日志留存。
