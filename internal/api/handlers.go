package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/qinyang/goLLM/internal/document"
	"github.com/qinyang/goLLM/internal/rag"
	"github.com/qinyang/goLLM/internal/vectorstore"
	"github.com/tmc/langchaingo/schema"
)

// Handler handles HTTP requests
type Handler struct {
	parser      *document.Parser
	splitter    *document.Splitter
	vectorStore *vectorstore.VectorStore
	ragChain    *rag.RAGChain
	uploadDir   string
	documents   map[string]*DocumentInfo
}

// DocumentInfo stores uploaded document information
type DocumentInfo struct {
	ID         string    `json:"id"`
	Filename   string    `json:"filename"`
	Type       string    `json:"type"`
	Size       int64     `json:"size"`
	UploadedAt time.Time `json:"uploaded_at"`
	ChunkCount int       `json:"chunk_count"`
}

// NewHandler creates a new API handler
func NewHandler(
	parser *document.Parser,
	splitter *document.Splitter,
	vectorStore *vectorstore.VectorStore,
	ragChain *rag.RAGChain,
	uploadDir string,
) *Handler {
	return &Handler{
		parser:      parser,
		splitter:    splitter,
		vectorStore: vectorStore,
		ragChain:    ragChain,
		uploadDir:   uploadDir,
		documents:   make(map[string]*DocumentInfo),
	}
}

// UploadHandler handles document upload
func (h *Handler) UploadHandler(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请上传文件",
		})
		return
	}
	defer file.Close()

	// Validate file extension
	ext := filepath.Ext(header.Filename)
	if ext != ".pdf" && ext != ".md" && ext != ".markdown" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "只支持 PDF 和 Markdown 文件",
		})
		return
	}

	// Generate unique ID and save file
	docID := uuid.New().String()
	filename := fmt.Sprintf("%s%s", docID, ext)
	filePath := filepath.Join(h.uploadDir, filename)

	// Create upload directory if not exists
	if err := os.MkdirAll(h.uploadDir, 0755); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "创建上传目录失败",
		})
		return
	}

	// Save file
	out, err := os.Create(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "保存文件失败",
		})
		return
	}
	defer out.Close()

	size, err := io.Copy(out, file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "写入文件失败",
		})
		return
	}

	// Parse document
	doc, err := h.parser.ParseFile(filePath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("解析文档失败: %v", err),
		})
		return
	}
	doc.ID = docID

	// Split into chunks
	chunks, err := h.splitter.SplitDocument(doc)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("分割文档失败: %v", err),
		})
		return
	}

	// Convert to schema.Document
	schemaDocs := make([]schema.Document, len(chunks))
	for i, chunk := range chunks {
		schemaDocs[i] = schema.Document{
			PageContent: chunk.Content,
			Metadata: map[string]interface{}{
				"document_id": docID,
				"chunk_index": i,
				"filename":    header.Filename,
			},
		}
	}

	// Add to vector store
	ctx := context.Background()
	if err := h.vectorStore.AddDocuments(ctx, schemaDocs, docID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("添加到向量库失败: %v", err),
		})
		return
	}

	// Store document info
	docInfo := &DocumentInfo{
		ID:         docID,
		Filename:   header.Filename,
		Type:       doc.Type,
		Size:       size,
		UploadedAt: time.Now(),
		ChunkCount: len(chunks),
	}
	h.documents[docID] = docInfo

	c.JSON(http.StatusOK, gin.H{
		"message":  "文档上传成功",
		"document": docInfo,
	})
}

// QueryHandler handles user queries
func (h *Handler) QueryHandler(c *gin.Context) {
	var req struct {
		Question string `json:"question" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "请提供问题",
		})
		return
	}

	if h.vectorStore.GetDocumentCount() == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "知识库为空，请先上传文档",
		})
		return
	}

	ctx := context.Background()
	result, err := h.ragChain.Query(ctx, req.Question)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fmt.Sprintf("查询失败: %v", err),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"question":    result.Question,
		"answer":      result.Answer,
		"num_sources": result.NumSources,
	})
}

// ListDocumentsHandler returns list of uploaded documents
func (h *Handler) ListDocumentsHandler(c *gin.Context) {
	docs := make([]*DocumentInfo, 0, len(h.documents))
	for _, doc := range h.documents {
		docs = append(docs, doc)
	}

	c.JSON(http.StatusOK, gin.H{
		"documents":   docs,
		"total_count": len(docs),
		"chunk_count": h.vectorStore.GetDocumentCount(),
	})
}

// StatsHandler returns system stats
func (h *Handler) StatsHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"document_count": len(h.documents),
		"chunk_count":    h.vectorStore.GetDocumentCount(),
	})
}
