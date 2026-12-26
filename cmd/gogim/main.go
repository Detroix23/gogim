/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/logic"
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

func help() {
	fmt.Println("Help.")
	for command, description := range COMMANDS {
		fmt.Printf("- `%s` : %s \n", command, description)
	}
}

func formatPath(path string) string {
	if !paths.PathExists(path) {
		return fmt.Sprintf("%s %s - %s.", icon(ICON_ERROR), path, "Path does not exit")
	} else if !git.IsRepository(path) {
		return fmt.Sprintf("%s %s - %s.", icon(ICON_ERROR), path, "Path is not a Git repository")
	} else {
		return fmt.Sprintf("%s %s.", icon(ICON_OK), path)
	}
}

func listRepositories(data *paths.Data) {
	fmt.Printf("Gogim known repositories (stored in `%s`) : \n", paths.Path())
	if len(data.Locals) > 0 {
		fmt.Print(strings.Join(logic.Map(data.Locals, formatPath), "\n"), "\n")
	} else {
		fmt.Println("(!) Empty database.")
	}
}

// Final writing, [paths.Save] all the updated `data`.
func writeRepositories(data *paths.Data) {
	paths.Save(data)
}

func addRepository(path string, data *paths.Data) {
	if !paths.PathExists(path) {
		log.Printf("(X) gogim.main.addRepository() path=%s does not exist.", path)
		return
	}
	if !git.IsRepository(path) {
		log.Printf("(X) gogim.main.addRepository() path=%s is not a Git repository.", path)
		return
	}
	paths.AddLocal(path, data)
}

func removeRepository(path string, data *paths.Data) {
	paths.RemoveLocal(path, data)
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

func main() {
	println("# Gogim. \n")
	data := paths.Get()

	if len(os.Args) <= 1 {
		help()
		os.Exit(EXIT_FAILURE)
	}

	switch os.Args[1] {
	case "help", "-h", "--help":
		help()
	case "list":
		listRepositories(&data)
	case "add":
		checkArgument("add", 2)
		addRepository(os.Args[2], &data)
		writeRepositories(&data)
	case "remove":
		checkArgument("remove", 2)
		removeRepository(os.Args[2], &data)
		writeRepositories(&data)
	case "run":
		fmt.Print("WIP. \n")
	}

	os.Exit(EXIT_SUCCESS)
}
