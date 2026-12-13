package git

import (
	"shw-cli/internal/cli"
	checkoutcmd "shw-cli/internal/commands/git/checkout"
	commitcmd "shw-cli/internal/commands/git/commit"
	prcmd "shw-cli/internal/commands/git/pr"
	pushcmd "shw-cli/internal/commands/git/push"
	repocmd "shw-cli/internal/commands/git/repo"
)

func Command() *cli.Command {
	git := &cli.Command{
		Name:        "git",
		Summary:     "Git helper commands",
		Description: "Commands for local and GitHub repository setup",
		Usage:       "shw git <command>",
	}

	git.AddChild(repocmd.Command())
	git.AddChild(pushcmd.Command())
	git.AddChild(commitcmd.Command())
	git.AddChild(prcmd.Command())
	git.AddChild(checkoutcmd.Command())
	return git
}
