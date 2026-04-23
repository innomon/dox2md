package converter

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

// Converter defines the interface for converting various file formats to Markdown.
type Converter interface {
	// Convert takes an io.Reader and returns the Markdown representation as a string.
	Convert(r io.Reader) (string, error)
}

// Registry manages the mapping between file extensions and converters.
type Registry struct {
	converters map[string]Converter
}

// NewRegistry creates a new Registry.
func NewRegistry() *Registry {
	return &Registry{
		converters: make(map[string]Converter),
	}
}

// Register adds a converter for a specific extension.
func (reg *Registry) Register(ext string, c Converter) {
	ext = strings.ToLower(strings.TrimPrefix(ext, "."))
	reg.converters[ext] = c
}

// Get returns a converter for the given file path based on its extension.
func (reg *Registry) Get(path string) (Converter, error) {
	ext := strings.ToLower(strings.TrimPrefix(filepath.Ext(path), "."))
	c, ok := reg.converters[ext]
	if !ok {
		return nil, fmt.Errorf("no converter registered for extension: %s", ext)
	}
	return c, nil
}
