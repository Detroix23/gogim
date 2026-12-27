/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"os"

	"github.com/detroix23/gogim/internal/cli"
	"github.com/detroix23/gogim/internal/paths"
)

func main() {
	data := paths.Get()

	if len(os.Args) <= 1 {
		cli.Help()
		os.Exit(cli.EXIT_FAILURE)
	}
	cli.SelectSubCommand(&data, os.Args[1], os.Args[2:])

	os.Exit(cli.EXIT_SUCCESS)
}
