# AgentsView 汉化增强版

基于 [kenn-io/agentsview](https://github.com/kenn-io/agentsview) v0.33.1 的社区增强版本。

## ✨ 新增功能

### 🇨🇳 完整中文界面
- 导航栏、侧栏、仪表盘、用量页、设置页全部汉化
- 运行时 DOM 翻译，无需修改 Svelte 源码
- 翻译覆盖 180+ UI 字符串

### 🔌 Reasonix Agent 支持
- 新增 `AgentReasonix` 解析器，完整支持 Reasonix 会话格式
- 自动发现 `%APPDATA%/reasonix/projects/` 和 `sessions/` 下的会话
- 支持 timestamp 格式 session ID、subagent、meta 文件解析
- 支持 archived sessions 发现

### 📊 增强的发现日志
- 日志输出新增 `workbuddy` 和 `reasonix` 计数

## 🚀 快速开始

```powershell
# 编译（需要 Go 1.24+ 和 MSYS2 GCC）
.\build_reasonix.ps1

# 启动
.\agentsview.exe serve

# 浏览器打开
# http://127.0.0.1:8080
```

## 📦 编译依赖

| 工具 | 版本 | 安装 |
|------|------|------|
| Go | 1.24+ | `winget install GoLang.Go` |
| GCC (MSYS2) | 16.1+ | `winget install Microsoft.VisualStudio.2022.BuildTools` 或安装 [MSYS2](https://www.msys2.org/) |
| Node.js | 22+ | `winget install OpenJS.NodeJS` |

## 🔧 修改清单

| 文件 | 说明 |
|------|------|
| `internal/parser/reasonix.go` | Reasonix 会话解析器（新增 ~380 行） |
| `internal/parser/types.go` | 添加 `AgentReasonix` 类型和 Registry 注册 |
| `internal/parser/types_test.go` | 测试补全 |
| `internal/sync/engine.go` | 发现日志 + classify + process + project 提取 |
| `frontend/dist/i18n-zh.js` | 运行时中文 DOM 翻译器 |
| `frontend/src/lib/i18n/zh-CN.ts` | 中文翻译映射表（260+ 条目） |
| `frontend/src/lib/i18n/index.ts` | i18n 工具函数 |
| `build_reasonix.ps1` | 一键编译脚本 |

## 📄 License

MIT — 继承自 [kenn-io/agentsview](https://github.com/kenn-io/agentsview)
