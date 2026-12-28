package do

import (
	"context"
	"fmt"
	"os"

	"github.com/jahid90/just/core/just"
	"github.com/jahid90/just/core/just/api"
	"github.com/urfave/cli/v3"
)

// Cmd A sub-command that prints a greeting
func Cmd() *cli.Command {
	return &cli.Command{
		Name:  "do",
		Usage: "Runs a command",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:    "config-file",
				Aliases: []string{"c"},
				Usage:   "the config file to use",
			},
			&cli.BoolFlag{
				Name:    "list",
				Aliases: []string{"l"},
				Usage:   "list the available commands",
			},
			&cli.BoolFlag{
				Name:    "short",
				Aliases: []string{"s"},
				Usage:   "list a short version of the available commands",
			},
			&cli.StringFlag{
				Name:    "output",
				Aliases: []string{"o"},
				Usage:   "Print config as json/yaml",
			},
			&cli.BoolFlag{
				Name:  "convert",
				Usage: "Convert config files between different versions",
			},
			&cli.StringFlag{
				Name:  "command",
				Usage: "Prints the command for a given alias",
			},
			&cli.StringSliceFlag{
				Name:  "vars",
				Usage: "Uses provided vars to interpolate into runs",
			},
			&cli.BoolFlag{
				Name:    "skip-failures",
				Aliases: []string{"k"},
				Usage:   "Keep going even if some steps fail",
			},
		},
		Action: func(ctx context.Context, cmd *cli.Command) error {

			// no args and no flags set; this means just the base command was run; show help and exit
			if cmd.Args().Len() == 0 && cmd.NumFlags() == 0 {
				return cli.ShowRootCommandHelp(cmd)
			}

			// get the config file name
			configFile, err := getConfigFileName(cmd)
			if err != nil {
				return err
			}

			// get the api client
			apiCtx := generateContext(cmd)
			api, err := just.GetApi(configFile, apiCtx)
			if err != nil {
				return err
			}

			// handle flags
			err = handleFlags(cmd, api)
			if err != nil {
				return err
			}

			// return if there are no args to run
			if cmd.Args().Len() == 0 {
				return nil
			}

			// TODO pass vars passed in cli to execute
			// run the command corresponding to the alias
			err = api.Execute(cmd.Args().First())
			if err != nil {
				return err
			}

			return nil
		},
	}
}

func generateContext(cmd *cli.Command) *api.Context {
	ctx := api.NewApiContext()

	if cmd.Bool("skip-failures") {
		ctx.WithSkipFailures()
	}

	return ctx
}

func handleFlags(cmd *cli.Command, api *api.JustApi) error {
	w := cmd.Root().Writer
	if w == nil {
		w = os.Stdout
	}

	// handle list flag
	if cmd.Bool("list") {

		// doesn't return anything yet
		_, err := api.ShowListing(false)
		if err != nil {
			return err
		}

		return nil
	}

	// handle list short flag
	if cmd.Bool("short") {
		_, err := api.ShowListing(true)
		if err != nil {
			return err
		}

		return nil
	}

	// handle output flag
	if len(cmd.String("output")) != 0 {

		formatted, err := api.Format(cmd.String("output"))
		if err != nil {
			return err
		}

		fmt.Fprintln(w, string(formatted))

		return nil
	}

	// if cmd.Bool("convert") {
	// 	converted, err := api.Convert()
	// 	if err != nil {
	// 		return err
	// 	}

	// 	fmt.Fprintln(w, string(converted))

	// 	return nil
	// }

	if len(cmd.String("command")) != 0 {
		command, err := api.ShowCommand(cmd.String("command"))
		if err != nil {
			return err
		}

		fmt.Fprintln(w, command)

		return nil
	}

	return nil
}
