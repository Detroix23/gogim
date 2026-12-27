package cli

import (
	"fmt"
	"os"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/paths"
)

type Command struct {
	Name          string
	ArgumentCount uint
	Description   string
}

func command(name string, argument_count uint, description string) Command {
	return Command{Name: name, ArgumentCount: argument_count, Description: description}
}

var COMMANDS map[string]Command = map[string]Command{
	"help":   command("help", 0, "Display all available commands."),
	"run":    command("run", 0, "Run the global updater : fetch and pull in all registered repositories."),
	"list":   command("list", 0, "List all known repositories and reports any errors."),
	"add":    command("add", 1, "Add a given `path` to the repository database."),
	"remove": command("remove", 1, "Remove a given `path` of the repository database."),
}

const EXIT_SUCCESS int = 0
const EXIT_FAILURE int = 1
const ICON_ERROR string = "X"
const ICON_OK string = "🗸"

// Formats the icon frame.
func icon(s string) string {
	return "(" + s + ")"
}

func formatPath(path string) string {
	if !paths.PathExists(path) {
		return fmt.Sprintf("%s `%s` - %s", icon(ICON_ERROR), path, "Path does not exit.")
	} else if !git.IsRepository(path) {
		return fmt.Sprintf("%s `%s` - %s", icon(ICON_ERROR), path, "Path is not a Git repository.")
	} else {
		return fmt.Sprintf("%s `%s`", icon(ICON_OK), path)
	}
}

// Returns `true` if a CLI argument is provided at the given `position`,
// Exits with [EXIT_FAILURE] else.
func checkArgument(command string, position uint) bool {
	if len(os.Args) <= int(position) {
		fmt.Printf("(X) checkArgument() Command `%s` required an argument on position %d.", command, position)
		os.Exit(EXIT_FAILURE)
	}
	return true
}
