package cli

import (
	"fmt"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/paths"
)

var COMMANDS map[string]string = map[string]string{
	"help":   "Takes 0 arguments. Display all available commands.",
	"run":    "Takes 0 arguments. Run the global updater : fetch and pull in all registered repositories.",
	"list":   "Takes 0 arguments. List all known repositories and reports any errors.",
	"add":    "Takes 1 argument. Add a given `path` to the repository database.",
	"remove": "Takes 1 argument. Remove a given `path` of the repository database.",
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
