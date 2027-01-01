# memos-cli

> **Go ≥ 1.21 要求** | 跨平台：Windows / Linux / macOS

**⚠️ 本项目无 UI**

memos-cli 是被 skill / agent 调用的 shell 工具，可观察入口在 stdout / stderr / 退出码。无 Web UI / TUI / 图形界面。

## 概述

memos-cli 提供了对 Memos HTTP API 的完整命令行封装，支持备忘录、评论、附件等全部功能。

## 项目结构

```
memos-cli/
├── cmd/                  # 命令定义
│   ├── root.go           # 根命令
│   ├── memo.go           # 备忘录命令
│   ├── comment.go        # 评论命令
│   ├── attachment.go     # 附件命令
│   └── whoami.go         # 用户信息命令
├── internal/             # 私有实现
│   ├── client/           # API 客户端
│   └── config/           # 配置管理
├── pkg/                  # 可复用的公共包
│   ├── config/           # 配置加载
│   ├── httpclient/       # HTTP 客户端
│   ├── output/           # 输出格式化
│   └── version/          # 版本信息
├── integration/          # 集成测试
├── main.go               # 入口文件
├── go.mod
├── Makefile
└── README.md
```

## 安装

### 从源码安装

```bash
git clone https://github.com/ANIAN0/memos-cli.git
cd memos-cli
go build -o memos-cli .
```

### 使用 go install

```bash
go install github.com/ANIAN0/memos-cli@latest
```

### 使用 Makefile

```bash
make install
```

### Release 二进制自管理

从 GitHub Release 下载的二进制不需要 Go 环境即可安装、更新和卸载：

```bash
# 安装当前二进制到默认用户 bin 目录
memos-cli install

# 安装到指定目录
memos-cli install --dir /path/to/bin

# 从最新 GitHub Release 更新当前二进制
memos-cli update

# 即使当前版本相同也强制重新下载
memos-cli update --force

# 卸载二进制，默认保留用户配置
memos-cli uninstall

# 卸载二进制并删除用户配置目录
memos-cli uninstall --purge
```

默认安装目录：

- Linux/macOS: `~/.local/bin`
- Windows: `%LOCALAPPDATA%\Programs\memos-cli`

如果安装目录不在 `PATH` 中，`install` 会输出提示。

## 配置

### 配置文件位置（按优先级）

1. `--config <path>` 命令行参数
2. `MEMOS_CLI_CONFIG` 环境变量
3. 二进制同级目录的 `config.yaml`（项目安装模式）
4. 用户目录：`~/.config/memos-cli/config.yaml`（Unix）或 `%APPDATA%\memos-cli\config.yaml`（Windows）

### 配置文件示例

```yaml
version: 1
instance_url: "https://memos.example.com"
access_token: "${MEMOS_TOKEN}"  # 支持环境变量插值
default_page_size: 10
default_visibility: "PRIVATE"
```

### 环境变量插值

配置文件中支持 `${ENV_VAR}` 格式的环境变量插值：

```yaml
access_token: "${MEMOS_TOKEN}"
```

运行前设置环境变量：

```bash
export MEMOS_TOKEN="your-token"
```

## Evework 接口

`instance_url` 填实例根地址。当前版本使用 `/api`，旧版仅提供 `/api/v1` 的实例需使用原来的 CLI 版本。命令名称和配置文件查找顺序保留。

- `whoami` 通过 `GET /api/auth/me` 获取当前账号，JSON 输出包含 `username`。
- `memo list` 和 `memo search` 默认只查顶层记录。按标签筛选可用 `--filter '"work" in tags'`，按更新时间排序可用 `--sort "update_time desc"`。
- 标签由服务端从正文解析。`--tags work,reading` 会在所给正文末尾加入 `#work #reading`。更新时须同时传入完整的 `--content`，单独传入标签会被拒绝。
- `comment create <memo-id> --content "回答"` 默认创建私密评论，使用 `--visibility PROTECTED` 可让本站登录用户查看。`--visibility` 支持 `PRIVATE`、`PROTECTED`、`PUBLIC`，独立于原记录设置。`comment list <memo-id>` 只返回直接评论。
- 记录、搜索、评论和附件列表均支持 `--page-size` 和 `--page-token`。使用 `--json` 时保留 `count` 和 `items`，有下一页时额外返回 `nextPageToken`。下一次请求沿用原筛选和排序条件。
- 附件上传使用 JSON 内联内容，下载通过文件路由读取。省略 `--output` 时按原文件名保存，已有同名文件则拒绝覆盖。外部链接附件请从原地址下载。
- 写请求失败时不会自动重发。结果不确定时，请先查询原记录。

## 子命令

### 备忘录（Memo）

| 命令 | 说明 |
|------|------|
| `memo create` | 创建新备忘录 |
| `memo get <id>` | 获取备忘录详情 |
| `memo list` | 列出备忘录 |
| `memo update <id>` | 更新备忘录 |
| `memo delete <id>` | 删除备忘录 |
| `memo search <query>` | 搜索备忘录 |

### 评论（Comment）

| 命令 | 说明 |
|------|------|
| `comment list <memo-id>` | 列出评论 |
| `comment create <memo-id>` | 创建评论 |

### 附件（Attachment）

| 命令 | 说明 |
|------|------|
| `attachment upload <file>` | 上传附件 |
| `attachment list` | 列出附件 |
| `attachment get <id>` | 下载附件 |
| `attachment delete <id>` | 删除附件 |

## 全局选项

| 选项 | 说明 |
|------|------|
| `--config <path>` | 指定配置文件路径 |
| `--json` | 输出 JSON 格式（可被 `jq` 解析） |
| `--verbose, -v` | 详细日志到 stderr |
| `--timeout <seconds>` | HTTP 请求超时（默认 60） |
| `--no-color` | 禁用颜色输出 |
| `--version` | 输出版本信息 |
| `--help, -h` | 显示帮助 |

### 生命周期命令

| 命令 | 说明 |
|------|------|
| `install [--dir <path>]` | 将当前二进制安装到用户 bin 目录 |
| `update [--force]` | 从最新 GitHub Release 下载并替换当前二进制 |
| `uninstall [--dir <path>] [--purge]` | 删除已安装二进制；`--purge` 同时删除用户配置 |

### 配置与补全

| 命令 | 说明 |
|------|------|
| `config path` | 显示配置搜索路径 |
| `config init [--path <path>] [--force]` | 创建示例配置文件 |
| `config validate` | 验证当前配置 |
| `config show [--redact=false]` | 显示当前配置，默认隐藏敏感字段 |
| `completion bash\|zsh\|fish\|powershell` | 生成 shell completion 脚本 |

## 退出码约定

| 退出码 | 含义 | 触发条件 |
|--------|------|----------|
| `0` | 成功 | 请求成功 |
| `1` | 客户端错误 | Memos 错误码 3/5/7/16 |
| `2` | 服务端错误 | 其他 Memos 错误码 |
| `3` | 网络错误 | DNS 失败、连接超时、连接拒绝 |
| `4` | 配置错误 | 配置文件不存在、字段缺失、环境变量未设置 |

错误详情输出到 stderr，成功数据输出到 stdout。

## 使用示例

```bash
# 创建备忘录
memos-cli memo create --content "Hello World" --visibility PRIVATE

# 列出备忘录
memos-cli memo list --page-size 10

# 搜索备忘录
memos-cli memo search "Hello"

# 上传附件
memos-cli attachment upload ./image.png

# 使用 JSON 输出
memos-cli memo list --json | jq '.items'
```

## 开发

```bash
# 运行测试
make test

# 清理构建产物
make clean
```

## 许可证

MIT License
