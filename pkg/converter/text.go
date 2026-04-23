package converter

import (
	"io"
	"io/ioutil"
)

// TextConverter implements the Converter interface for plain text files.
type TextConverter struct{}

// NewTextConverter creates a new TextConverter.
func NewTextConverter() *TextConverter {
	return &TextConverter{}
}

// Convert reads plain text and returns it.
func (c *TextConverter) Convert(r io.Reader) (string, error) {
	data, err := ioutil.ReadAll(r)
	if err != nil {
		return "", err
	}
	return string(data), nil
}
