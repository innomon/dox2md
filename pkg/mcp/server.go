package mcp

import (
	"context"
	"fmt"
	"os"

	"dox2md/pkg/converter"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Server wraps the MCP server.
type Server struct {
	mcpServer *mcp.Server
	reg       *converter.Registry
}

// NewServer creates a new MCP server for dox2md.
func NewServer(reg *converter.Registry) *Server {
	s := mcp.NewServer(
		&mcp.Implementation{
			Name:    "dox2md",
			Version: "0.1.0",
		},
		nil,
	)

	type ConvertArgs struct {
		Path string `json:"path" jsonschema:"description=The absolute path to the file to convert to Markdown"`
	}

	mcp.AddTool(s, &mcp.Tool{
		Name:        "convert_file",
		Description: "Converts a document (PDF, DOCX, XLSX, PPTX, HTML) to Markdown.",
	}, func(ctx context.Context, req *mcp.CallToolRequest, args ConvertArgs) (*mcp.CallToolResult, any, error) {
		conv, err := reg.Get(args.Path)
		if err != nil {
			return nil, nil, err
		}

		f, err := os.Open(args.Path)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to open file: %w", err)
		}
		defer f.Close()

		markdown, err := conv.Convert(f)
		if err != nil {
			return nil, nil, fmt.Errorf("conversion failed: %w", err)
		}

		return &mcp.CallToolResult{
			Content: []mcp.Content{
				&mcp.TextContent{
					Text: markdown,
				},
			},
		}, nil, nil
	})

	return &Server{
		mcpServer: s,
		reg:       reg,
	}
}

// Run starts the MCP server on stdio.
func (s *Server) Run(ctx context.Context) error {
	return s.mcpServer.Run(ctx, &mcp.StdioTransport{})
}
