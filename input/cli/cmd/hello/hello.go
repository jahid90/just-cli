package hello

import (
	"context"
	"fmt"
	"os"

	"github.com/urfave/cli/v3"
)

// Cmd A sub-command that prints a greeting
func Cmd() *cli.Command {
	return &cli.Command{
		Name:  "hello",
		Usage: "Says hello",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			w := cmd.Root().Writer
			if w == nil {
				w = os.Stdout
			}

			user, ok := os.LookupEnv("USER")

			if !ok {
				fmt.Fprintln(w, "Hello Stranger!")
			} else {
				fmt.Fprintf(w, "Hello, %s!\n", user)
			}

			return nil
		},
	}
}
