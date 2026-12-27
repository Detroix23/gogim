package cli

import (
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/logic"
	"github.com/detroix23/gogim/internal/paths"
)

func Help() {
	fmt.Println("Help.")
	for command, description := range COMMANDS {
		fmt.Printf("- `%s` : %s \n", command, description)
	}
}

func ListRepositories(data *paths.Data) {
	fmt.Printf("Gogim known repositories (stored in `%s`) : \n", data.Path)
	if len(data.Locals) > 0 {
		fmt.Print(strings.Join(logic.Map(data.Locals, formatPath), "\n"), "\n")
	} else {
		fmt.Println("(!) Empty database.")
	}
}

// Final writing, [paths.Save] all the updated `data`.
func WriteRepositories(data *paths.Data) {
	paths.Save(data)
}

func AddRepository(path string, data *paths.Data) {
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

func RemoveRepository(path string, data *paths.Data) {
	paths.RemoveLocal(path, data)
}

// Returns `true` if a CLI argument is provided at the given `position`,
// Exits with [EXIT_FAILURE] else.
func CheckArgument(command string, position uint) bool {
	if len(os.Args) <= int(position) {
		fmt.Printf("(X) checkArgument() Command `%s` required an argument on position %d.", command, position)
		os.Exit(EXIT_FAILURE)
	}
	return true
}

func SelectSubCommand(data *paths.Data, subcommand string) {
	switch subcommand {
	case "help", "-h", "--help":
		Help()
	case "list":
		ListRepositories(data)
	case "add":
		CheckArgument("add", 2)
		AddRepository(os.Args[2], data)
		WriteRepositories(data)
	case "remove":
		CheckArgument("remove", 2)
		RemoveRepository(os.Args[2], data)
		WriteRepositories(data)
	case "run":
		log.Print("WIP. \n")
	}
}
