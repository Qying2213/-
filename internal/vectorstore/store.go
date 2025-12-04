package vectorstore

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"sync"

	"github.com/google/uuid"
	"github.com/tmc/langchaingo/embeddings"
	"github.com/tmc/langchaingo/schema"
)

// VectorStore is an in-memory vector store with persistence
type VectorStore struct {
	mu        sync.RWMutex
	embedder  embeddings.Embedder
	documents []StoredDocument
	dataPath  string
}

// StoredDocument represents a document with its embedding
type StoredDocument struct {
	ID         string                 `json:"id"`
	DocumentID string                 `json:"document_id"`
	ChunkIndex int                    `json:"chunk_index"`
	Content    string                 `json:"content"`
	Embedding  []float32              `json:"embedding"`
	Metadata   map[string]interface{} `json:"metadata,omitempty"`
}

// NewVectorStore creates a new vector store
func NewVectorStore(embedder embeddings.Embedder, dataPath string) *VectorStore {
	return &VectorStore{
		embedder:  embedder,
		documents: make([]StoredDocument, 0),
		dataPath:  dataPath,
	}
}

// AddDocuments adds documents to the store
func (v *VectorStore) AddDocuments(ctx context.Context, docs []schema.Document, docID string) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	// Extract texts for embedding
	texts := make([]string, len(docs))
	for i, doc := range docs {
		texts[i] = doc.PageContent
	}

	// Generate embeddings
	embeds, err := v.embedder.EmbedDocuments(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to generate embeddings: %w", err)
	}

	// Store documents with embeddings
	for i, doc := range docs {
		stored := StoredDocument{
			ID:         uuid.New().String(),
			DocumentID: docID,
			ChunkIndex: i,
			Content:    doc.PageContent,
			Embedding:  embeds[i],
			Metadata:   doc.Metadata,
		}
		v.documents = append(v.documents, stored)
	}

	// Persist to disk
	return v.Save()
}

// SimilaritySearch finds the most similar documents to a query
func (v *VectorStore) SimilaritySearch(ctx context.Context, query string, k int) ([]schema.Document, error) {
	v.mu.RLock()
	defer v.mu.RUnlock()

	if len(v.documents) == 0 {
		return nil, nil
	}

	// Generate query embedding
	queryEmbed, err := v.embedder.EmbedQuery(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to embed query: %w", err)
	}

	// Calculate similarities
	type scored struct {
		doc   StoredDocument
		score float64
	}

	scores := make([]scored, len(v.documents))
	for i, doc := range v.documents {
		scores[i] = scored{
			doc:   doc,
			score: cosineSimilarity(queryEmbed, doc.Embedding),
		}
	}

	// Sort by similarity (descending)
	for i := 0; i < len(scores)-1; i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].score > scores[i].score {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	// Take top k
	if k > len(scores) {
		k = len(scores)
	}

	result := make([]schema.Document, k)
	for i := 0; i < k; i++ {
		result[i] = schema.Document{
			PageContent: scores[i].doc.Content,
			Metadata:    scores[i].doc.Metadata,
		}
	}

	return result, nil
}

// Save persists the vector store to disk
func (v *VectorStore) Save() error {
	if v.dataPath == "" {
		return nil
	}

	data, err := json.MarshalIndent(v.documents, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal documents: %w", err)
	}

	err = os.WriteFile(v.dataPath, data, 0644)
	if err != nil {
		return fmt.Errorf("failed to write to file: %w", err)
	}

	return nil
}

// Load loads the vector store from disk
func (v *VectorStore) Load() error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if v.dataPath == "" {
		return nil
	}

	data, err := os.ReadFile(v.dataPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil // File doesn't exist yet
		}
		return fmt.Errorf("failed to read file: %w", err)
	}

	err = json.Unmarshal(data, &v.documents)
	if err != nil {
		return fmt.Errorf("failed to unmarshal documents: %w", err)
	}

	return nil
}

// GetDocumentCount returns the number of stored document chunks
func (v *VectorStore) GetDocumentCount() int {
	v.mu.RLock()
	defer v.mu.RUnlock()
	return len(v.documents)
}

// GetUniqueDocuments returns unique document IDs
func (v *VectorStore) GetUniqueDocuments() []string {
	v.mu.RLock()
	defer v.mu.RUnlock()

	seen := make(map[string]bool)
	var result []string

	for _, doc := range v.documents {
		if !seen[doc.DocumentID] {
			seen[doc.DocumentID] = true
			result = append(result, doc.DocumentID)
		}
	}

	return result
}

// cosineSimilarity calculates the cosine similarity between two vectors
func cosineSimilarity(a, b []float32) float64 {
	if len(a) != len(b) {
		return 0
	}

	var dotProduct, normA, normB float64
	for i := 0; i < len(a); i++ {
		dotProduct += float64(a[i]) * float64(b[i])
		normA += float64(a[i]) * float64(a[i])
		normB += float64(b[i]) * float64(b[i])
	}

	if normA == 0 || normB == 0 {
		return 0
	}

	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}
