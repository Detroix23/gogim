/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"fmt"
	"os"

	"github.com/detroix23/gogim/logic"
)

func main() {
	println("# Gogim. \n")

	println("\n## Test : repositories.")
	data := logic.Get()
	fmt.Println("Repositories:", os.Getenv(logic.REPOSITORIES), data)
	logic.AddLocal("a.git", &data)
	logic.AddLocal("b.git", &data)
	fmt.Println("R:", data)
	fmt.Println("F:", string(logic.Format(&data)))
	logic.Save(&data)

	println("\n## Test : paths.")
	paths1 := []string{
		"./main.go", "main.go", "logic/git.go", "logic", "logic/", "/mnt/c",
		"../main.go", "asdsad", "logic/asdadsa",
	}
	for _, path := range paths1 {
		fmt.Printf("- %s : %v\n", path, logic.PathExists(path))
	}

	println("\n## Test : git.")
	out, err := logic.GetVersion()
	fmt.Printf("Git version: %+v  error=%v\n", out, err)
	println("Repositorism : ")
	logic.IterLocals(
		&data,
		func(p string) { fmt.Printf("- %s .git=%v \n", p, logic.IsRepository(p)) },
	)
}
