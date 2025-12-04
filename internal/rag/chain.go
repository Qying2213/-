package rag

import (
	"context"
	"fmt"
	"strings"

	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/schema"
)

// VectorSearcher interface for similarity search
type VectorSearcher interface {
	SimilaritySearch(ctx context.Context, query string, k int) ([]schema.Document, error)
}

// RAGChain implements Retrieval-Augmented Generation
type RAGChain struct {
	llm          llms.Model
	vectorStore  VectorSearcher
	topK         int
	systemPrompt string
}

// NewRAGChain creates a new RAG chain
func NewRAGChain(llm llms.Model, vectorStore VectorSearcher) *RAGChain {
	return &RAGChain{
		llm:         llm,
		vectorStore: vectorStore,
		topK:        4,
		systemPrompt: `你是一个专业的知识库助手。请根据提供的文档内容回答用户的问题。

规则：
1. 只根据提供的文档内容回答问题
2. 如果文档中没有相关信息，请诚实地说"根据现有文档，我无法找到相关信息"
3. 回答要准确、简洁、专业
4. 可以引用文档中的关键内容来支持你的回答`,
	}
}

// WithTopK sets the number of documents to retrieve
func (r *RAGChain) WithTopK(k int) *RAGChain {
	r.topK = k
	return r
}

// WithSystemPrompt sets a custom system prompt
func (r *RAGChain) WithSystemPrompt(prompt string) *RAGChain {
	r.systemPrompt = prompt
	return r
}

// Query performs RAG query and returns the answer
func (r *RAGChain) Query(ctx context.Context, question string) (*QueryResult, error) {
	// Retrieve relevant documents
	docs, err := r.vectorStore.SimilaritySearch(ctx, question, r.topK)
	if err != nil {
		return nil, fmt.Errorf("failed to search documents: %w", err)
	}

	// Build context from retrieved documents
	var contextParts []string
	for i, doc := range docs {
		contextParts = append(contextParts, fmt.Sprintf("[文档 %d]\n%s", i+1, doc.PageContent))
	}
	context := strings.Join(contextParts, "\n\n")

	// Build the prompt
	userPrompt := fmt.Sprintf(`基于以下文档内容回答问题：

---文档内容---
%s
---文档内容结束---

用户问题: %s

请根据上述文档内容回答问题：`, context, question)

	// Generate response using LLM
	messages := []llms.MessageContent{
		llms.TextParts(llms.ChatMessageTypeSystem, r.systemPrompt),
		llms.TextParts(llms.ChatMessageTypeHuman, userPrompt),
	}

	response, err := r.llm.GenerateContent(ctx, messages)
	if err != nil {
		return nil, fmt.Errorf("failed to generate response: %w", err)
	}

	answer := ""
	if len(response.Choices) > 0 {
		answer = response.Choices[0].Content
	}

	return &QueryResult{
		Question:   question,
		Answer:     answer,
		Sources:    docs,
		NumSources: len(docs),
	}, nil
}

// QueryResult represents the result of a RAG query
type QueryResult struct {
	Question   string            `json:"question"`
	Answer     string            `json:"answer"`
	Sources    []schema.Document `json:"-"`
	NumSources int               `json:"num_sources"`
}
