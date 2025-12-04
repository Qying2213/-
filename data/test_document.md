# LangChainGo 知识库助手测试文档

这是一个用于测试 RAG 系统的示例文档。

## 项目简介

LangChainGo 是 LangChain 框架的 Go 语言实现，它提供了构建 LLM 应用的强大工具集。

## 核心概念

### 1. 文档加载器 (Document Loaders)

文档加载器用于从各种来源加载文档，包括：

- PDF 文件
- Markdown 文件
- 网页内容
- 数据库

### 2. 文本分割器 (Text Splitters)

文本分割器将长文档分割成小块，常用的分割器有：

- RecursiveCharacterTextSplitter: 递归字符分割
- TokenTextSplitter: 基于 Token 的分割

### 3. Embeddings

Embedding 模型将文本转换为向量表示，用于语义搜索。支持的模型包括：

- OpenAI Embeddings
- HuggingFace Embeddings
- 本地模型

### 4. 向量存储 (Vector Stores)

向量存储用于保存和检索文档向量，支持：

- 内存存储
- PostgreSQL + pgvector
- MongoDB Atlas

### 5. RAG 链 (RAG Chain)

RAG (Retrieval-Augmented Generation) 结合检索和生成：

1. 用户提问
2. 检索相关文档
3. 将文档作为上下文
4. LLM 生成回答

## 使用示例

```go
// 创建 RAG 链
ragChain := rag.NewRAGChain(llm, vectorStore)

// 查询
result, err := ragChain.Query(ctx, "什么是 LangChainGo？")
```

## 最佳实践

1. **分块大小**: 推荐 500-1000 字符
2. **重叠设置**: 10-20% 的重叠可以保持上下文
3. **检索数量**: 通常检索 3-5 个最相关的文档块

## 常见问题

Q: 如何选择 Embedding 模型？
A: 对于中文场景，建议使用支持中文的模型如 text-embedding-ada-002。

Q: 向量存储如何选择？
A: 开发阶段可以使用内存存储，生产环境建议使用 PostgreSQL 或 MongoDB。
