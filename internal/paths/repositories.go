package paths

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"

	"github.com/detroix23/gogim/internal/logic"
)

// System's environment variable that holds the path to repository JSON.
const REPOSITORIES string = "GOGIM_DATA"
const SEPARATOR string = ":"

type Data struct {
	Locals []string
}

func MapLocals[T any](data *Data, f func(p string) T) []T {
	l := make([]T, len(data.Locals))
	for i, p := range data.Locals {
		l[i] = f(p)
	}
	return l
}

func IterLocals(data *Data, f func(p string)) {
	for _, p := range data.Locals {
		f(p)
	}
}

// Get Gogim's database path from environment variables.
func Path() (path string) {
	path = os.Getenv(REPOSITORIES)
	if path == "" {
		panic(fmt.Errorf("(X) logic.repository.Get() $%s is empty.", REPOSITORIES))
	}
	if !PathExists(path) {
		logic.CheckError(CreateEmptyFile(path))
	}
	return
}

// Gets the environment variables at [REPOSITORIES] and
// split its content on [SEPARATOR].
func Get() (data Data) {
	path := Path()
	file, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("(X) logic.repository.Get() : error reading file $%s=%s", REPOSITORIES, path)
		panic(err)
	}
	if len(file) > 0 {
		logic.CheckError(json.Unmarshal(file, &data))
	} else {
		data = Data{}
	}
	return
}

// Add `repository` to `data` if not already saved.
func AddLocal(repository string, data *Data) {
	if !slices.Contains(data.Locals, repository) {
		data.Locals = append(data.Locals, repository)
	}
}

// Formats `data` to bytes.
func Format(data *Data) (b []byte) {
	b, err := json.Marshal(*data)
	logic.CheckError(err)
	return
}

func Save(data *Data) error {
	return os.WriteFile(Path(), Format(data), PERMISSION_WRITE)
}
