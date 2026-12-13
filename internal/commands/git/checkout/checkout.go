package checkout

import (
	"fmt"
	"strings"

	"shw-cli/internal/cli"
	"shw-cli/internal/utils"
)

const remoteName = "origin"

func Command() *cli.Command {
	checkout := &cli.Command{
		Name:        "checkout",
		Summary:     "Git checkout helpers",
		Description: "Commands for switching branches",
		Usage:       "shw git checkout <command>",
	}

	checkout.AddChild(&cli.Command{
		Name:        "default",
		Summary:     "Switch to the repo's default branch",
		Description: fmt.Sprintf("Runs `git switch <default-branch>`, where the default branch is the one %s/HEAD points to", remoteName),
		Usage:       "shw git checkout default",
		Run:         runDefault,
	})

	return checkout
}

func runDefault(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: shw git checkout default")
	}

	branch, err := defaultBranch()
	if err != nil {
		return err
	}

	return utils.RunCommand("git", "switch", branch)
}

func defaultBranch() (string, error) {
	remoteHead := "refs/remotes/" + remoteName + "/HEAD"
	output, err := utils.CaptureCommand("git", "symbolic-ref", "--short", remoteHead)
	if err != nil {
		return "", fmt.Errorf("failed to detect the default branch (try `git remote set-head %s --auto`): %w", remoteName, err)
	}

	return strings.TrimPrefix(strings.TrimSpace(output), remoteName+"/"), nil
}
