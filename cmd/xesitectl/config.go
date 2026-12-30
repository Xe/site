package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	"github.com/google/subcommands"
	"xeiaso.net/v4/internal/config"
)

type configCommand struct{}

func (configCommand) Name() string           { return "config" }
func (configCommand) Synopsis() string       { return "Validate or format site configuration" }
func (configCommand) Usage() string          { return "xesitectl config validate | fmt [--check]\n" }
func (configCommand) SetFlags(*flag.FlagSet) {}
func (configCommand) Execute(_ context.Context, f *flag.FlagSet, _ ...any) subcommands.ExitStatus {
	var err error
	switch {
	case f.Arg(0) == "validate" && f.NArg() == 1:
		_, err = config.Load("config")
	case f.Arg(0) == "fmt" && (f.NArg() == 1 || f.NArg() == 2 && f.Arg(1) == "--check"):
		err = config.Format("config", f.NArg() == 2)
	default:
		fmt.Fprint(os.Stderr, configCommand{}.Usage())
		return subcommands.ExitUsageError
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return subcommands.ExitFailure
	}
	return subcommands.ExitSuccess
}
