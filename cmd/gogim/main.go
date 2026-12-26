/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/logic"
	"github.com/detroix23/gogim/internal/paths"
)

const ICON_ERROR string = "X"
const ICON_OK string = "🗸"

func main() {
	println("# Gogim. \n")
	data := paths.Get()

	listRepositories(&data)
	addRepository("/home/wslfedora/go/src/github.com/detroix23/gogim", &data)
	addRepository("/home/wslfedora/go/src/github.com/detroix23/goexpr", &data)
	listRepositories(&data)

	writeRepositories(&data)
}

// Formats the icon frame.
func icon(s string) string {
	return "(" + s + ")"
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
