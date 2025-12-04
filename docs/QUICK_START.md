# 🚀 智能知识库助手 - 快速上手指南

本指南将帮助你在 **5 分钟内** 启动并运行这个基于 RAG 的私有知识库系统。

---

## 📋 环境要求

| 组件    | 版本要求 | 说明             |
| ------- | -------- | ---------------- |
| Go      | 1.21+    | 后端运行环境     |
| Node.js | 18+      | 前端开发（可选） |
| Ollama  | 最新版   | 本地 LLM 服务    |

---

## 🎯 一键启动 (最快方式)

### Step 1: 安装并启动 Ollama

```bash
# macOS 用户
brew install ollama

# 或从官网下载: https://ollama.com/download
```

### Step 2: 下载所需模型

```bash
# 下载 LLM 模型 (用于问答，约 4GB)
ollama pull qwen2.5:7b

# 下载 Embedding 模型 (用于向量化，约 500MB)
ollama pull nomic-embed-text
```

### Step 3: 启动 Ollama 服务

```bash
ollama serve
```

> 💡 保持这个终端窗口打开，Ollama 会在后台运行

### Step 4: 启动知识库服务

打开新终端，进入项目目录：

```bash
cd goLLM
go run main.go
```

### Step 5: 开始使用！

打开浏览器访问: **http://localhost:8081**

---

## 🎨 界面使用指南

### 上传文档

1. 点击页面上的「上传文档」按钮
2. 选择 PDF 或 Markdown 文件
3. 等待文档处理完成（会显示处理进度）

### 提问查询

1. 在底部输入框输入你的问题
2. 按回车或点击发送按钮
3. AI 会基于上传的文档内容回答

### 示例问题

假设你上传了一份产品说明书，可以这样提问：

- "这个产品的主要功能是什么？"
- "如何安装使用？"
- "有哪些注意事项？"

---

## 📁 项目结构速览

```
goLLM/
├── main.go                 # 🚀 程序入口
├── internal/
│   ├── api/               # 🌐 HTTP API 接口
│   │   ├── handler.go     # 请求处理器
│   │   └── router.go      # 路由配置
│   ├── document/          # 📄 文档处理模块
│   │   ├── parser.go      # PDF/MD 解析
│   │   └── splitter.go    # 文本切分
│   ├── vectorstore/       # 💾 向量存储
│   │   └── store.go       # 内存+JSON 持久化
│   └── rag/               # 🤖 RAG 链
│       └── chain.go       # 检索增强生成
├── frontend/              # 🎨 Vue 3 前端源码
├── web/                   # 📦 前端构建产物
└── data/                  # 💽 数据存储目录
    ├── uploads/           # 上传的文档
    └── vectors.json       # 向量数据
```

---

## ⚙️ 常用配置

### 更换 LLM 模型

```bash
# 使用更大的模型 (更准确，但更慢)
OLLAMA_MODEL=qwen2.5:14b go run main.go

# 使用 llama3
OLLAMA_MODEL=llama3:8b go run main.go
```

### 修改端口

```bash
PORT=3000 go run main.go
```

### 连接远程 Ollama

```bash
OLLAMA_HOST=http://remote-server:11434 go run main.go
```

---

## 🔧 开发模式

如果你想修改前端代码：

```bash
# 终端 1: 启动后端
go run main.go

# 终端 2: 启动前端开发服务器
cd frontend
npm install    # 首次运行需要
npm run dev
```

前端开发服务器会在 http://localhost:5173 启动，支持热更新。

---

## 🔌 API 接口快速参考

| 接口             | 方法 | 说明     | 示例                                                          |
| ---------------- | ---- | -------- | ------------------------------------------------------------- |
| `/api/upload`    | POST | 上传文档 | `curl -F 'file=@doc.pdf' localhost:8081/api/upload`           |
| `/api/query`     | POST | 提问     | `curl -X POST -d '{"query":"问题"}' localhost:8081/api/query` |
| `/api/documents` | GET  | 文档列表 | `curl localhost:8081/api/documents`                           |
| `/api/stats`     | GET  | 系统统计 | `curl localhost:8081/api/stats`                               |

---

## ❓ 常见问题

### Q: 启动时报错 "LLM 连接失败"

**解决方案**:

1. 确保 Ollama 正在运行: `ollama serve`
2. 确保模型已下载: `ollama list`

### Q: 上传文档后没有反应

**解决方案**:

1. 检查控制台是否有错误信息
2. 确保文件是 PDF 或 Markdown 格式
3. 文件不能太大（建议 < 10MB）

### Q: 回答质量不好

**解决方案**:

1. 尝试使用更大的模型: `OLLAMA_MODEL=qwen2.5:14b`
2. 上传更多相关文档
3. 提问时尽量具体

### Q: 响应速度很慢

**解决方案**:

1. 使用更小的模型: `OLLAMA_MODEL=qwen2.5:3b`
2. 确保电脑有足够的内存 (建议 16GB+)
3. 如有 GPU，Ollama 会自动使用

---

## 🚀 下一步

- 📚 阅读 [README.md](../README.md) 了解更多功能
- 🔍 查看 `internal/` 目录了解核心实现
- 🎨 修改 `frontend/` 自定义界面

---

**祝你使用愉快！** 🎉

如有问题，欢迎提 Issue: https://github.com/Qying2213/-/issues
