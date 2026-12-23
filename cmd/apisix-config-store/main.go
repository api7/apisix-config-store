// SPDX-License-Identifier: Apache-2.0

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"runtime/debug"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("apisix-config-store", flag.ContinueOnError)
	flags.SetOutput(stderr)
	version := flags.Bool("version", false, "print the build version and exit")
	flags.Usage = func() {
		fmt.Fprintf(flags.Output(), "Usage: %s [--version]\n", flags.Name())
		fmt.Fprintln(flags.Output(), "This development build does not start a configuration service.")
		flags.PrintDefaults()
	}

	if err := flags.Parse(args); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected argument: %s\n", flags.Arg(0))
		return 2
	}
	if *version {
		v := "devel"
		if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
			v = info.Main.Version
		}
		fmt.Fprintln(stdout, flags.Name(), v)
		return 0
	}

	flags.SetOutput(stdout)
	flags.Usage()
	return 0
}
