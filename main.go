package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/qinyang/goLLM/internal/api"
	"github.com/qinyang/goLLM/internal/document"
	"github.com/qinyang/goLLM/internal/rag"
	"github.com/qinyang/goLLM/internal/vectorstore"
	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/llms/ollama"
)

func main() {
	fmt.Println("🚀 启动智能知识库助手 (Ollama 版)...")

	// Get Ollama model from env or use default
	model := os.Getenv("OLLAMA_MODEL")
	if model == "" {
		model = "qwen2.5:7b" // 默认使用 qwen2.5，中文支持较好
	}

	embeddingModel := os.Getenv("OLLAMA_EMBEDDING_MODEL")
	if embeddingModel == "" {
		embeddingModel = "nomic-embed-text" // 默认 embedding 模型
	}

	ollamaHost := os.Getenv("OLLAMA_HOST")
	if ollamaHost == "" {
		ollamaHost = "http://localhost:11434"
	}

	// Get working directory
	workDir, err := os.Getwd()
	if err != nil {
		log.Fatalf("❌ 获取工作目录失败: %v", err)
	}

	// Initialize directories
	dataDir := filepath.Join(workDir, "data")
	uploadDir := filepath.Join(dataDir, "uploads")
	vectorDataPath := filepath.Join(dataDir, "vectors.json")

	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		log.Fatalf("❌ 创建数据目录失败: %v", err)
	}

	fmt.Printf("📦 初始化 LLM 模型 (%s)...\n", model)

	// Initialize Ollama LLM
	llm, err := ollama.New(
		ollama.WithModel(model),
		ollama.WithServerURL(ollamaHost),
	)
	if err != nil {
		log.Fatalf("❌ 初始化 LLM 失败: %v\n💡 请确保 Ollama 已启动并运行了模型: ollama run %s", err, model)
	}

	fmt.Printf("🔢 初始化 Embedding 模型 (%s)...\n", embeddingModel)

	// Initialize Ollama for embeddings
	embeddingLLM, err := ollama.New(
		ollama.WithModel(embeddingModel),
		ollama.WithServerURL(ollamaHost),
	)
	if err != nil {
		log.Fatalf("❌ 初始化 Embedding 模型失败: %v\n💡 请运行: ollama pull %s", err, embeddingModel)
	}

	// Initialize embedder
	embedder, err := embeddings.NewEmbedder(embeddingLLM)
	if err != nil {
		log.Fatalf("❌ 初始化 Embedder 失败: %v", err)
	}

	fmt.Println("💾 初始化向量存储...")

	// Initialize vector store
	store := vectorstore.NewVectorStore(embedder, vectorDataPath)
	if err := store.Load(); err != nil {
		log.Printf("⚠️ 加载向量数据失败 (可能是首次运行): %v", err)
	} else {
		count := store.GetDocumentCount()
		if count > 0 {
			fmt.Printf("✅ 已加载 %d 个知识块\n", count)
		}
	}

	fmt.Println("🔗 初始化 RAG 链...")

	// Initialize RAG chain
	ragChain := rag.NewRAGChain(llm, store)

	// Test LLM connection
	fmt.Println("🔌 测试 LLM 连接...")
	ctx := context.Background()
	_, err = llm.Call(ctx, "你好")
	if err != nil {
		log.Fatalf("❌ LLM 连接测试失败: %v\n💡 请确保 Ollama 正在运行: ollama serve", err)
	}
	fmt.Println("✅ LLM 连接成功")

	fmt.Println("🌐 初始化 API 服务...")

	// Initialize API handler
	parser := document.NewParser()
	splitter := document.DefaultSplitter()
	handler := api.NewHandler(parser, splitter, store, ragChain, uploadDir)

	// Setup router
	router := api.SetupRouter(handler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8081"
	}

	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("✨ 服务已启动: http://localhost:%s\n", port)
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println("")
	fmt.Println("📌 使用说明:")
	fmt.Println("   1. 打开浏览器访问上述地址")
	fmt.Println("   2. 上传 PDF 或 Markdown 文档")
	fmt.Println("   3. 在聊天框中提问")
	fmt.Println("")
	fmt.Printf("🤖 当前模型: %s\n", model)
	fmt.Printf("📊 Embedding: %s\n", embeddingModel)
	fmt.Println("")
	fmt.Println("⌨️  按 Ctrl+C 停止服务")
	fmt.Println("")

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("❌ 服务启动失败: %v", err)
	}
}
