/*
# Gogim : system-wide Git repository manager.

main.go
*/
package main

import (
	"fmt"
	"os"

	repositories "github.com/detroix23/gogim/logic"
)

func main() {
	fmt.Println("# Gogim. \n")

	data := repositories.Get()
	fmt.Println("Repositories:", os.Getenv(repositories.REPOSITORIES), data)
	repositories.AddLocal("a.git", &data)
	repositories.AddLocal("b.git", &data)
	repositories.AddRemote("z.git", &data)
	repositories.AddRemote("y.git", &data)
	fmt.Println("R:", data)
	fmt.Println("F:", string(repositories.Format(&data)))
	repositories.Save(&data)
}
