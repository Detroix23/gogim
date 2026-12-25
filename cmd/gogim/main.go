/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"fmt"
	"os"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/paths"
)

func main() {
	println("# Gogim. \n")

	println("\n## Test : repositories.")
	data := paths.Get()
	fmt.Println("Repositories:", os.Getenv(paths.REPOSITORIES), data)
	paths.AddLocal("a.git", &data)
	paths.AddLocal("b.git", &data)
	fmt.Println("R:", data)
	fmt.Println("F:", string(paths.Format(&data)))
	paths.Save(&data)

	println("\n## Test : paths.")
	paths1 := []string{
		"./main.go", "main.go", "logic/git.go", "logic", "logic/", "/mnt/c",
		"../main.go", "asdsad", "logic/asdadsa",
	}
	for _, path := range paths1 {
		fmt.Printf("- %s : %v\n", path, paths.PathExists(path))
	}

	println("\n## Test : git.")
	out, err := git.GetVersion()
	fmt.Printf("Git version: %+v  error=%v\n", out, err)
	println("Repositorism : ")
	paths.IterLocals(
		&data,
		func(p string) { fmt.Printf("- %s .git=%v \n", p, git.IsRepository(p)) },
	)
}
