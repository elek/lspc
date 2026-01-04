package main

import (
	"context"
	"fmt"

	"github.com/elek/lspc/powernap/pkg/lsp"
)

type DocumentSymbols struct {
	WithLsp
	Path string `arg:""`
}

func (d *DocumentSymbols) Run() error {
	return d.RunWithLSP(func(ctx context.Context, client *lsp.Client) error {
		resp, err := client.DocumentSymbols(ctx, d.Path)
		if err != nil {
			return err
		}
		for _, res := range resp {
			fmt.Println(res.Name, res.Kind, res.Detail, res.Range.Start, res.Range.End)
		}
		return nil
	})
}
