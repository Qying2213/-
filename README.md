# 智能知识库助手

基于 LangChainGo + Vue 3 + Ollama 构建的企业级 RAG 私有知识库系统。

## ✨ 功能特性

- 📄 **文档解析** - 支持 PDF 和 Markdown 文档上传
- 🔍 **智能检索** - 基于语义相似度的知识检索
- 🤖 **AI 问答** - 基于文档内容的智能问答
- 💾 **持久化存储** - 向量数据自动保存和加载
- 🎨 **现代 UI** - Vue 3 + TypeScript + 深色主题
- 🆓 **完全免费** - 使用 Ollama 本地模型，无需 API Key

## 🛠️ 技术栈

- **后端**: Go + LangChainGo + Gin
- **前端**: Vue 3 + TypeScript + Vite
- **LLM**: Ollama (qwen2.5)
- **Embedding**: Ollama (nomic-embed-text)

## 🚀 快速开始

### 1. 安装 Ollama

从 https://ollama.com 下载并安装 Ollama

### 2. 下载模型

```bash
# 下载 LLM 模型 (中文支持好)
ollama pull qwen2.5:7b

# 下载 Embedding 模型
ollama pull nomic-embed-text
```

### 3. 启动 Ollama

```bash
ollama serve
```

### 4. 运行服务

```bash
go run main.go
```

### 5. 访问界面

打开浏览器访问 http://localhost:8081

## ⚙️ 配置选项

| 环境变量               | 默认值                 | 说明            |
| ---------------------- | ---------------------- | --------------- |
| OLLAMA_MODEL           | qwen2.5:7b             | LLM 模型        |
| OLLAMA_EMBEDDING_MODEL | nomic-embed-text       | Embedding 模型  |
| OLLAMA_HOST            | http://localhost:11434 | Ollama 服务地址 |
| PORT                   | 8080                   | 服务端口        |

### 使用其他模型

```bash
# 使用更大的模型
OLLAMA_MODEL=qwen2.5:14b go run main.go

# 使用 llama3
OLLAMA_MODEL=llama3:8b go run main.go
```

## 📁 项目结构

```
goLLM/
├── main.go                    # 入口文件
├── internal/
│   ├── document/              # 文档解析模块
│   ├── vectorstore/           # 向量存储模块
│   ├── rag/                   # RAG 链模块
│   └── api/                   # API 接口
├── frontend/                  # Vue 3 源码
└── web/                       # 前端构建输出
```

## 🔧 开发模式

```bash
# 终端 1: 启动后端
go run main.go

# 终端 2: 启动前端开发服务器
cd frontend
npm run dev
```

## 📡 API 接口

| 方法 | 路径           | 说明     |
| ---- | -------------- | -------- |
| POST | /api/upload    | 上传文档 |
| POST | /api/query     | 提问查询 |
| GET  | /api/documents | 文档列表 |
| GET  | /api/stats     | 系统统计 |

## 📝 License

MIT
