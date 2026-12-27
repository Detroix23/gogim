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

var ICON_ERROR string = Codei(STYLE_BOLD, COLOR_RED) + "X" + FIN
var ICON_OK string = Codei(STYLE_BOLD, COLOR_GREEN) + "🗸" + FIN

// Formats the icon frame.
func icon(s string) string {
	return "(" + s + ")"
}

func formatPath(path string) string {
	if !paths.PathExists(path) {
		return fmt.Sprintf(
			"%s `%s%s%s` - %s%s%s", icon(ICON_ERROR), Codei(STYLE_BOLD, COLOR_WHITE), path, FIN,
			Codei(STYLE_DIM, COLOR_RED), "Path does not exit", FIN,
		)
	} else if !git.IsRepository(path) {
		return fmt.Sprintf(
			"%s `%s%s%s` - %s%s%s", icon(ICON_ERROR), Codei(STYLE_BOLD, COLOR_WHITE), path, FIN,
			Codei(STYLE_DIM, COLOR_RED), "Path is not a Git repository", FIN,
		)
	} else {
		return fmt.Sprintf("%s `%s%s%s`", icon(ICON_OK), Codei(STYLE_BOLD, COLOR_WHITE), path, FIN)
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
