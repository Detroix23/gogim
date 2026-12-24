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
	fmt.Println("# Gogim. \n")

	data := logic.Get()
	fmt.Println("Repositories:", os.Getenv(logic.REPOSITORIES), data)
	logic.AddLocal("a.git", &data)
	logic.AddLocal("b.git", &data)
	fmt.Println("R:", data)
	fmt.Println("F:", string(logic.Format(&data)))
	logic.Save(&data)

	out, err := logic.GetVersion()
	fmt.Printf("Git version: %v  error=%v", out, err)
}
