package main

import (
	"github.com/alecthomas/kong"
)

type Cli struct {
	FindReferences  FindReferences  `cmd:"" help:"Find references in the codebase."`
	ReqHover        RequestHover    `cmd:"" help:"Request hover information at a specific position."`
	IncomCalls      IncomingCalls   `cmd:"" help:"Incoming calls."`
	DocumentSymbols DocumentSymbols `cmd:"" help:"Document symbols."`
	IncomingCalls   IncomingCalls   `cmd:"" help:"Incoming calls."`
}

func main() {
	c := Cli{}
	ktx := kong.Parse(&c)
	ktx.FatalIfErrorf(ktx.Run())
}
