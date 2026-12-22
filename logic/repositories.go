package logic

import (
	"encoding/json"
	"fmt"
	"os"
)

// System's environment variable that holds the path to repository JSON.
const REPOSITORIES string = "GOGIM_DATA"
const SEPARATOR string = ":"

type Data struct {
	Locals  []string
	Remotes []string
}

func CheckError(err error) {
	if err != nil {
		println("(X) CheckError() caught : ")
		panic(err)
	}
}

func Path() (path string) {
	path = os.Getenv(REPOSITORIES)
	if path == "" {
		panic(fmt.Errorf("(X) logic.repository.Get() $%s is empty.", REPOSITORIES))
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
	CheckError(json.Unmarshal(file, &data))
	return
}

// Add `repository` to `data`.
func AddLocal(repository string, data *Data) {
	data.Locals = append(data.Locals, repository)
}

// Add `remote` to `data`.
func AddRemote(remote string, data *Data) {
	data.Remotes = append(data.Remotes, remote)
}

// Formats `data` to bytes.
func Format(data *Data) (b []byte) {
	b, err := json.Marshal(*data)
	CheckError(err)
	return
}

func Save(data *Data) error {
	return os.WriteFile(Path(), Format(data), 0644)
}
