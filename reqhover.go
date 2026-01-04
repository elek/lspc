package main

import (
	"context"

	"github.com/charmbracelet/x/powernap/pkg/config"
	"github.com/charmbracelet/x/powernap/pkg/lsp/protocol"
	"github.com/charmbracelet/x/powernap/pkg/registry"
)

type RequestHover struct {
	Server  string `help:"The language server to use." default:"gopls"`
	Project string `help:"The project path." default:"."`
	File    string `arg:"" help:"The file to find references in."`
	Line    int    `arg:"" help:"The line number."`
	Char    int    `arg:"" help:"The character position."`
}

func (c *RequestHover) Run() error {
	ctx := context.Background()
	reg := registry.New()
	m := config.NewManager()
	m.LoadDefaults()
	reg.LoadConfig(m)
	cl, err := reg.StartServer(ctx, c.Server, c.Project)
	if err != nil {
		return err
	}
	defer func() {
		_ = cl.Shutdown(ctx)
	}()
	hover, err := cl.RequestHover(ctx, c.File, protocol.Position{
		Line:      uint32(c.Line),
		Character: uint32(c.Char),
	})
	if err != nil {
		return err
	}
	println(hover.Contents.Value)
	return nil
}
