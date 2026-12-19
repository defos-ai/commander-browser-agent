package main

import (
	"fmt"
	"os"

	agent "github.com/defos-ai/commander-browser-agent"
	"github.com/defos-ai/commander-browser-agent/cli"
)

// --version prints the release tag stamped at build time; unstamped builds print an empty line.
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--version" {
		fmt.Println(agent.Version)
		return
	}
	os.Exit(cli.Main(os.Args[1:], os.Stderr))
}
