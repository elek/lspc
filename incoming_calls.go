package main

import (
	"context"
	"fmt"

	"github.com/elek/lspc/powernap/pkg/lsp"
	"github.com/elek/lspc/powernap/pkg/lsp/protocol"
)

type IncomingCalls struct {
	WithLsp
	Path string `arg:""`
	Line int    `arg:""`
	Char int    `arg:""`
}

func (c *IncomingCalls) Run() error {
	return c.RunWithLSP(func(ctx context.Context, client *lsp.Client) error {
		params := protocol.CallHierarchyPrepareParams{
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
		resp, err := lsp.Call[protocol.CallHierarchyPrepareParams, []protocol.CallHierarchyItem](ctx, client, "textDocument/prepareCallHierarchy", params)
		if err != nil {
			return err
		}

		if len(resp) == 0 {
			fmt.Println("no results")
			return nil
		}
		params2 := protocol.CallHierarchyIncomingCallsParams{
			Item: resp[0],
		}

		resp2, err := lsp.Call[protocol.CallHierarchyIncomingCallsParams, []protocol.CallHierarchyIncomingCall](ctx, client, "callHierarchy/incomingCalls", params2)
		if err != nil {
			return err
		}
		for _, item := range resp2 {
			fmt.Println(item.From.URI, item.From.Name, item.From.Detail, item.From.Range.Start, item.From.Range.End)
		}
		return nil
	})
}
