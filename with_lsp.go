package main

import (
	"context"
	"path/filepath"

	"github.com/elek/lspc/powernap/pkg/config"
	"github.com/elek/lspc/powernap/pkg/lsp"
	"github.com/elek/lspc/powernap/pkg/registry"
)

type WithLsp struct {
	Server  string `help:"The language server to use." default:"gopls"`
	Project string `help:"The project path." default:"."`
}

func (w *WithLsp) RunWithLSP(cb func(context.Context, *lsp.Client) error) error {
	ctx := context.Background()
	reg := registry.New()
	m := config.NewManager()
	m.LoadDefaults()
	err := reg.LoadConfig(m)
	if err != nil {
		return err
	}
	if w.Project == "." {
		w.Project, _ = filepath.Abs(w.Project)
	}
	cl, err := reg.StartServer(ctx, w.Server, w.Project)
	if err != nil {
		return err
	}
	defer func() {
		_ = cl.Shutdown(ctx)
	}()
	cl.IsInitialized()
	err = cb(ctx, cl)
	return err

}
