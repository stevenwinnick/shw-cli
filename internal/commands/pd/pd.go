package pd

import (
	"fmt"
	"io"
	"os"
	"strings"

	"shw-cli/internal/cli"
	"shw-cli/internal/utils"
)

const worktreePathPrefix = "worktree "

func Command() *cli.Command {
	pd := &cli.Command{
		Name:        "pd",
		Summary:     "Print a directory path for shell navigation",
		Description: `Resolve and print directory paths, designed for use with a shell wrapper like: shwcd() { local dir; dir="$(shw pd "$@")" && cd -- "$dir"; }`,
		Usage:       "shw pd <command>",
	}

	pd.AddChild(&cli.Command{
		Name:        "primary",
		Summary:     "Print the root of the repo's primary worktree",
		Description: "Print the root directory of the primary worktree (the original clone) of the repo containing the current directory",
		Usage:       "shw pd primary",
		Run:         runPrimary,
	})

	return pd
}

func runPrimary(args []string) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: shw pd primary")
	}
	return Primary(".", os.Stdout)
}

func Primary(dir string, stdout io.Writer) error {
	output, err := utils.CaptureCommandInDir(dir, "git", "worktree", "list", "--porcelain")
	if err != nil {
		return err
	}

	// Git always lists the primary worktree record first, terminated by a blank line
	var path string
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSuffix(line, "\r")
		if line == "" {
			break
		}
		if line == "bare" {
			return fmt.Errorf("repository is bare and has no primary worktree")
		}
		if p, ok := strings.CutPrefix(line, worktreePathPrefix); ok && path == "" {
			path = p
		}
	}
	if path == "" {
		return fmt.Errorf("could not find the primary worktree in `git worktree list` output")
	}

	_, err = fmt.Fprintln(stdout, path)
	return err
}
