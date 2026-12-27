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
		fmt.Printf("- `%s` : Takes %d arguments. %s \n", command, description.ArgumentCount, description.Description)
	}
}

func listRepositories(data *paths.Data) {
	fmt.Printf("Gogim known repositories (stored in `%s`) : \n", data.Path)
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

func runManager(data *paths.Data, options []string) {
	logic.Iter(data.Locals, func(path string) {
		fmt.Print(formatPath(path), ":")
		response := git.Manage(path)
		fmt.Println(response.ToString(
			logic.GetMaxBitflag(git.Responses),
			git.ManagerResponseFormater,
		))
	})
}

func SelectSubCommand(data *paths.Data, subcommand string) {
	switch subcommand {
	case "help", "-h", "--help":
		Help()
	case "list":
		listRepositories(data)
	case "add":
		checkArgument("add", 2)
		addRepository(os.Args[2], data)
		writeRepositories(data)
	case "remove":
		checkArgument("remove", 2)
		removeRepository(os.Args[2], data)
		writeRepositories(data)
	case "run":
		runManager(data, []string{})
	default:
		fmt.Printf("(!) Unknown sub-command `%s`.", subcommand)
		Help()
	}
}
