package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDocumentSymbols(t *testing.T) {
	d := DocumentSymbols{
		WithLsp: WithLsp{
			Server:  "gopls",
			Project: ".",
		},
		Path: "example/service.go",
	}
	err := d.Run()
	require.NoError(t, err)
}
