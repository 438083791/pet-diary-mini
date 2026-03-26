package tests

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMaintainability_ArchitectureBoundary(t *testing.T) {
	files := []string{
		filepath.Join("..", "internal", "handler", "web_handler.go"),
	}
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read file failed: %v", err)
		}
		text := string(content)
		if strings.Contains(text, "internal/repository") {
			t.Fatalf("handler should not import repository layer directly")
		}
	}
}
