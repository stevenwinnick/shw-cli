package main

import (
	"os"

	"shw-cli/internal/cli"
	gitcmd "shw-cli/internal/commands/git"
	pdcmd "shw-cli/internal/commands/pd"
	robotscmd "shw-cli/internal/commands/robots"
	updatecmd "shw-cli/internal/commands/update"
)

func main() {
	root := cli.RootCommand(gitcmd.Command(), updatecmd.Command(), robotscmd.Command(), pdcmd.Command())
	os.Exit(cli.Run(root, os.Args[1:], os.Stdout, os.Stderr))
}
