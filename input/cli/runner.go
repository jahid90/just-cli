package cli

import (
	"context"
	"log"
	"os"

	"github.com/jahid90/just/core/logger"
	"github.com/jahid90/just/input/cli/cmd"
	"github.com/urfave/cli/v3"
)

// NewCommand constructs the root CLI command for just.
func NewCommand(gitVersion string) *cli.Command {
	subCommands := cmd.GetSubCommands()

	var rootFlags []cli.Flag
	var rootAction cli.ActionFunc
	for _, sub := range subCommands {
		if sub.Name == "do" {
			// Promote do's flags to root so they are persistent and not shadowed
			// when invoking `just --config-file <file> do <alias>` under urfave/cli/v3.
			rootFlags = sub.Flags
			rootAction = sub.Action
			sub.Flags = nil
			break
		}
	}

	return &cli.Command{
		Name:  "just",
		Usage: "A command runner",
		Description: "Runs commands defined by aliases in a config file.\n" +
			"Looks for a config file named just.json/just.yaml in the current directory.\n" +
			"A different config file can be provided using the `--config-file` switch\n" +
			"\n" +
			"Usage examples:\n" +
			"\tTo list the available commands, run `just --list`\n" +
			"\tTo execute a command, run `just <alias>`" +
			"\n" +
			"\n" +
			"If no sub-command is passed, `do` is inferred.",
		Version:  "1.0.0 - " + gitVersion,
		Flags:    rootFlags,
		Commands: subCommands,
		Action:   rootAction,
	}
}

func Run(gitVersion string) {

	// Disable timestamps in log messages
	log.SetFlags(log.Flags() &^ (log.Ldate | log.Ltime))

	err := NewCommand(gitVersion).Run(context.Background(), os.Args)

	if err != nil {
		logger.Fatal(err)
	}
}
