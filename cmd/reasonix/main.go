// Command poseidonix is a config- and plugin-driven coding agent CLI.
package main

import (
	"os"

	"poseidonix/internal/cli"

	// Blank imports wire compile-time built-ins into their registries.
	_ "poseidonix/internal/provider/anthropic"
	_ "poseidonix/internal/provider/openai"
	_ "poseidonix/internal/tool/builtin"
)

// version is injected at build time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(cli.Run(os.Args[1:], version))
}
