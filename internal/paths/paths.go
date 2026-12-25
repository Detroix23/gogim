package paths

import (
	"os"

	"github.com/detroix23/gogim/internal/logic"
)

const PERMISSION_WRITE os.FileMode = 0644

func PathExists(path string) bool {
	return !os.IsNotExist(logic.ExtractError(os.Stat(path)))
}

func CreateEmptyFile(path string) error {
	return os.WriteFile(path, []byte{}, PERMISSION_WRITE)
}
