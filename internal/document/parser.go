package document

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Document represents a parsed document with its content
type Document struct {
	ID       string `json:"id"`
	Filename string `json:"filename"`
	Content  string `json:"content"`
	Type     string `json:"type"` // "pdf" or "markdown"
}

// Parser handles document parsing
type Parser struct{}

// NewParser creates a new document parser
func NewParser() *Parser {
	return &Parser{}
}

// ParseFile parses a file based on its extension
func (p *Parser) ParseFile(filePath string) (*Document, error) {
	ext := strings.ToLower(filepath.Ext(filePath))
	filename := filepath.Base(filePath)

	var content string
	var docType string
	var err error

	switch ext {
	case ".pdf":
		content, err = p.ParsePDF(filePath)
		docType = "pdf"
	case ".md", ".markdown":
		content, err = p.ParseMarkdown(filePath)
		docType = "markdown"
	default:
		return nil, fmt.Errorf("unsupported file type: %s", ext)
	}

	if err != nil {
		return nil, err
	}

	return &Document{
		Filename: filename,
		Content:  content,
		Type:     docType,
	}, nil
}

// ParsePDF extracts text content from a PDF file
func (p *Parser) ParsePDF(filePath string) (string, error) {
	f, r, err := pdf.Open(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to open PDF: %w", err)
	}
	defer f.Close()

	var buf bytes.Buffer
	reader, err := r.GetPlainText()
	if err != nil {
		return "", fmt.Errorf("failed to extract text from PDF: %w", err)
	}

	_, err = io.Copy(&buf, reader)
	if err != nil {
		return "", fmt.Errorf("failed to read PDF content: %w", err)
	}

	content := buf.String()
	// Clean up the content
	content = cleanText(content)

	return content, nil
}

// ParseMarkdown reads and cleans markdown content
func (p *Parser) ParseMarkdown(filePath string) (string, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read markdown file: %w", err)
	}

	content := string(data)
	// Remove markdown formatting for cleaner text
	content = stripMarkdown(content)

	return content, nil
}

// cleanText removes extra whitespace and normalizes text
func cleanText(text string) string {
	// Replace multiple spaces with single space
	spaceRegex := regexp.MustCompile(`\s+`)
	text = spaceRegex.ReplaceAllString(text, " ")

	// Remove leading/trailing whitespace from each line
	lines := strings.Split(text, "\n")
	var cleanedLines []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			cleanedLines = append(cleanedLines, line)
		}
	}

	return strings.Join(cleanedLines, "\n")
}

// stripMarkdown removes common markdown syntax for cleaner text
func stripMarkdown(text string) string {
	// Remove headers
	headerRegex := regexp.MustCompile(`^#{1,6}\s+`)
	lines := strings.Split(text, "\n")
	var cleanedLines []string

	for _, line := range lines {
		// Remove header markers
		line = headerRegex.ReplaceAllString(line, "")

		// Remove bold/italic markers
		line = regexp.MustCompile(`\*\*([^*]+)\*\*`).ReplaceAllString(line, "$1")
		line = regexp.MustCompile(`\*([^*]+)\*`).ReplaceAllString(line, "$1")
		line = regexp.MustCompile(`__([^_]+)__`).ReplaceAllString(line, "$1")
		line = regexp.MustCompile(`_([^_]+)_`).ReplaceAllString(line, "$1")

		// Remove inline code markers
		line = regexp.MustCompile("`([^`]+)`").ReplaceAllString(line, "$1")

		// Remove links but keep text
		line = regexp.MustCompile(`\[([^\]]+)\]\([^)]+\)`).ReplaceAllString(line, "$1")

		// Remove images
		line = regexp.MustCompile(`!\[[^\]]*\]\([^)]+\)`).ReplaceAllString(line, "")

		// Remove list markers
		line = regexp.MustCompile(`^[\s]*[-*+]\s+`).ReplaceAllString(line, "")
		line = regexp.MustCompile(`^[\s]*\d+\.\s+`).ReplaceAllString(line, "")

		line = strings.TrimSpace(line)
		if line != "" {
			cleanedLines = append(cleanedLines, line)
		}
	}

	return strings.Join(cleanedLines, "\n")
}
