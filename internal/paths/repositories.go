package paths

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path"
	"slices"

	"github.com/detroix23/gogim/internal/logic"
)

// System's environment variable that holds the path to repository JSON.
const REPOSITORIES string = "GOGIM_DATA"

// Default path in user's home directory.
const DEFAULT_PATH string = ".local/share/gogim/gogim.json"

type Data struct {
	Path   string   `json:"-"`
	Locals []string `json:"locals"`
}

func GenerateDefaultPath() string {
	directory, err := os.UserHomeDir()
	if err != nil {
		log.Fatal(err)
	}
	return path.Join(directory, DEFAULT_PATH)
}

func MapLocals[T any](data *Data, f func(p string) T) []T {
	return logic.Map(data.Locals, f)
}

func IterLocals(data *Data, f func(p string)) {
	logic.Iter(data.Locals, f)
}

// Get Gogim's database path from environment variables.
func Path() (path string) {
	path = os.Getenv(REPOSITORIES)
	if path == "" {
		path = GenerateDefaultPath()
		fmt.Printf("(!) logic.repository.Get() $%s is empty, falling to default `%v`.\n", REPOSITORIES, path)
	}
	if !PathExists(path) {
		logic.CheckError(CreateEmptyFile(path))
	}
	return
}

// Gets the environment variables at [REPOSITORIES] and
// parse its JSON content to [Data].
func Get() (data Data) {
	path := Path()
	file, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf(
			"(X) logic.repository.Get() : error reading file $%s=%s. Details : %v",
			REPOSITORIES, path, err,
		)
	}
	if len(file) > 0 {
		logic.CheckError(json.Unmarshal(file, &data))
		data.Path = path
	} else {
		data = Data{
			Path:   path,
			Locals: []string{},
		}
	}
	return
}

// Add `repository` to `data` if not already saved.
func AddLocal(repository string, data *Data) {
	if !slices.Contains(data.Locals, repository) {
		logic.Push(&data.Locals, repository)
	}
}

// Updated `data.Locals` by remove all occurrences of `repository`.
func RemoveLocal(repository string, data *Data) {
	new := []string{}
	for _, r := range data.Locals {
		if r != repository {
			logic.Push(&new, r)
		}
	}
	data.Locals = new
}

// Formats `data` to bytes.
func Format(data *Data) (b []byte) {
	b, err := json.Marshal(*data)
	logic.CheckError(err)
	return
}

func Save(data *Data) error {
	return os.WriteFile(data.Path, Format(data), PERMISSION_WRITE)
}
