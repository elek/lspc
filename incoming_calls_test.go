package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIncomingCalls(t *testing.T) {
	d := IncomingCalls{
		WithLsp: WithLsp{
			Server:  "gopls",
			Project: ".",
		},
		Path: "example/service.go",
		Line: 4,
		Char: 5,
	}
	err := d.Run()
	require.NoError(t, err)
}
