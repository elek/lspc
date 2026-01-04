package main

import (
	"context"
	"fmt"

	"github.com/elek/lspc/powernap/pkg/lsp"
	"github.com/elek/lspc/powernap/pkg/lsp/protocol"
)

type FindReferences struct {
	WithLsp
	Path string `arg:""`
	Line int    `arg:""`
	Char int    `arg:""`
}

func (c *FindReferences) Run() error {
	return c.RunWithLSP(func(ctx context.Context, client *lsp.Client) error {
		params := protocol.ReferenceParams{
			TextDocumentPositionParams: protocol.TextDocumentPositionParams{
				TextDocument: protocol.TextDocumentIdentifier{
					URI: protocol.URIFromPath(c.Path),
				},
				Position: protocol.Position{
					Line:      uint32(c.Line),
					Character: uint32(c.Char),
				},
			},
		}
		resp, err := lsp.Call[protocol.ReferenceParams, []protocol.Location](ctx, client, "textDocument/references", params)
		if err != nil {
			return err
		}
		for _, loc := range resp {
			fmt.Println(loc.URI, loc.Range)
		}

		return nil
	})
}
