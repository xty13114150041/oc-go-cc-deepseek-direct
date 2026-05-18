# oc-go-cc-deepseek-direct

[English README](./README.md)

`oc-go-cc-deepseek-direct` 是 `oc-go-cc` 的一个**侧分支 / 衍生 fork**，目标很窄，不是一个已经产品化打磨好的通用发布版。

之所以单独分出这个分支，是因为如果把 Claude Code 直接指向 DeepSeek 的 Anthropic 兼容接口，Claude Code 前台通常会看到“第三方 Anthropic 兼容网关 + 非 Claude 模型名”，这会让一些 Claude-facing 的内部功能、入口或能力开关不出现。

这个分支的核心思路是：

- Claude Code 前台继续看到 `claude-opus-*`、`claude-sonnet-*` 这类 Claude 风格模型名
- 代理层接住这些请求
- 在发给上游之前，把模型名替换成真实的 DeepSeek 模型，例如 `deepseek-v4-pro` 或 `deepseek-v4-flash`
- 上游实际走 DeepSeek 的 Anthropic 兼容接口

这样做的目的，不是“把 DeepSeek 真的变成 Claude”，而是让 Claude Code 前台**继续把它识别成 Claude 风格模型**，从而更容易保住某些依赖前台模型身份的内部功能。

## 这是什么

把它理解成下面三件事就对了：

- 一个服务于特定 Claude Code + DeepSeek 工作流的分支
- 一个为了保留 Claude-facing 行为而做的兼容层 / hack
- 一个实验性实现，不保证没有粗糙边角

有些用户在意的功能，例如某些内部 UI 入口、模型相关 gating、审查/评审类入口，更可能只在 Claude Code 仍然看到 `claude-opus-*` / `claude-sonnet-*` 时出现；如果前台直接暴露成 `deepseek-v4-*`，这些入口可能就没了。

## 重要提醒

这个分支是比较 **vibe / pragmatic** 地快速做出来的，为了解决一个具体问题，不是按“正式产品”标准从头严密设计的。

所以请默认它可能有问题：

- 它依赖 Claude Code 当前前台行为和识别逻辑
- Claude Code 未来版本可能改变这套行为
- DeepSeek 兼容接口未来也可能变
- 某些边缘请求、工具调用、流式行为、历史消息回放，可能还存在没踩到的坑

如果你打算用它，请把它当作：

- 可用的实验分支
- 需要自己复核和回归测试的实现
- 出问题时可能需要自己读代码和打补丁的仓库

## 它做了什么

典型别名映射如下：

- `claude-opus-*` -> `deepseek-v4-pro`
- `claude-sonnet-*` -> `deepseek-v4-flash`
- `claude-haiku-*` -> `deepseek-v4-flash`

这个分支里最关键的定制点有：

- 支持 per-model `anthropic_base_url`
- 支持 per-model `api_key`
- 支持 per-model `use_anthropic_endpoint`
- 支持把原始 Anthropic 请求直接转发到上游前，先替换模型名

## 依赖

- Go 1.21+（如果你要本地构建）
- 通过环境变量提供 `DEEPSEEK_API_KEY`

## 快速开始

### 1. 构建

```bash
make build
```

### 2. 复制样例配置

```bash
cp config.example.deepseek-direct.json ~/.config/oc-go-cc/config.json
```

### 3. 导出 DeepSeek API Key

```bash
export DEEPSEEK_API_KEY="your-deepseek-key"
```

### 4. 启动代理

```bash
./bin/oc-go-cc serve --config ~/.config/oc-go-cc/config.json
```

### 5. 让 Claude Code 指向本地代理

```bash
export ANTHROPIC_BASE_URL=http://127.0.0.1:4002
export ANTHROPIC_AUTH_TOKEN=unused
```

## 关于配置里还留着的旧命名

仓库里的配置结构仍然保留了一些历史命名，比如：

- `provider: "opencode-go"`
- `opencode_go`

在这个分支里，这些名字主要是为了**兼容旧 schema**，并不表示它在核心路径上仍然依赖 OpenCode Go。

对于这个直连分支，真正起作用的是每个模型项上的：

- `anthropic_base_url`
- `api_key`
- `use_anthropic_endpoint`

例如：

```json
{
  "model_id": "deepseek-v4-flash",
  "anthropic_base_url": "https://api.deepseek.com/anthropic/v1/messages",
  "api_key": "${DEEPSEEK_API_KEY}",
  "use_anthropic_endpoint": true
}
```

## macOS 启动样例

仓库里只提供**样例文件**，不是可直接拿来用的个人机器配置：

- `run-oc-go-cc.example.sh`
- `start-oc-go-cc.example.command`
- `oc-go-cc-deepseek-direct.example.plist`

使用前请先：

1. 复制成你自己的本地文件名
2. 替换成你自己的路径、label 和日志目录
3. 把密钥放到环境变量或 secret store，不要写进仓库

## 隐私与公开发布说明

这个公开副本特意去掉了：

- 个人绝对路径
- 本地用户名
- 机器私有的 launchd label
- 本地日志路径
- 明文 API key / bearer token

如果你再基于它继续公开发布，建议继续遵守：

- 不要提交真实 `config.json`
- 不要提交带真实请求的日志
- 不要硬编码 `/Users/<name>/...` 之类的路径
- 密钥只放环境变量或 secret 管理系统

## 仓库结构

- `cmd/oc-go-cc/` - CLI 入口
- `internal/client/` - 上游请求处理
- `internal/handlers/` - `/v1/messages` 处理
- `internal/transformer/` - Anthropic 请求/响应转换
- `internal/router/` - 路由与 fallback 逻辑
- `config.example.deepseek-direct.json` - 可公开分发的 DeepSeek 直连样例配置
- `configs/config.example.json` - 最小通用样例配置

## 给维护者的话

如果你公开发布这个分支，文档最好始终保持这几个口径一致：

- 它是 DeepSeek 直连分支，不是 OpenCode Go 发布物
- 它的价值在于保留 Claude Code 前台的 Claude 身份感知
- 它是实验分支，不应被描述成严密、稳定、全场景无坑的实现

## 法律与项目状态声明

本仓库是 `oc-go-cc` 的一个非官方、实验性衍生版本，服务于特定兼容性工作流。它与 Anthropic、Claude Code、DeepSeek 以及上游 `oc-go-cc` 项目不存在官方隶属、背书或支持关系。

`Claude`、`Anthropic`、`DeepSeek` 及其他产品名称、商标或服务标识，均归各自权利人所有。本文档中提及这些名称，仅用于说明互操作性与兼容性行为。

随着上游产品、API、前台行为或服务政策变化，本项目可能随时失效。项目按 “as is” 状态提供，不对兼容性、合规性或特定用途适用性作任何保证。

使用者应自行确认其具体使用方式符合相关产品条款、平台政策及适用法律。
