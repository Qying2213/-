package document

import (
	"strings"

	"github.com/tmc/langchaingo/textsplitter"
)

// Splitter handles text chunking for RAG
type Splitter struct {
	ChunkSize    int
	ChunkOverlap int
}

// NewSplitter creates a text splitter with specified parameters
func NewSplitter(chunkSize, chunkOverlap int) *Splitter {
	return &Splitter{
		ChunkSize:    chunkSize,
		ChunkOverlap: chunkOverlap,
	}
}

// DefaultSplitter returns a splitter with default parameters
func DefaultSplitter() *Splitter {
	return NewSplitter(500, 50)
}

// SplitText splits text into chunks using LangChainGo's text splitter
func (s *Splitter) SplitText(text string) ([]string, error) {
	splitter := textsplitter.NewRecursiveCharacter(
		textsplitter.WithChunkSize(s.ChunkSize),
		textsplitter.WithChunkOverlap(s.ChunkOverlap),
	)

	chunks, err := splitter.SplitText(text)
	if err != nil {
		return nil, err
	}

	// Filter out empty chunks
	var result []string
	for _, chunk := range chunks {
		chunk = strings.TrimSpace(chunk)
		if chunk != "" {
			result = append(result, chunk)
		}
	}

	return result, nil
}

// SplitDocument splits a document into chunks
func (s *Splitter) SplitDocument(doc *Document) ([]DocumentChunk, error) {
	chunks, err := s.SplitText(doc.Content)
	if err != nil {
		return nil, err
	}

	var result []DocumentChunk
	for i, chunk := range chunks {
		result = append(result, DocumentChunk{
			DocumentID: doc.ID,
			ChunkIndex: i,
			Content:    chunk,
		})
	}

	return result, nil
}

// DocumentChunk represents a chunk of a document
type DocumentChunk struct {
	DocumentID string `json:"document_id"`
	ChunkIndex int    `json:"chunk_index"`
	Content    string `json:"content"`
}
