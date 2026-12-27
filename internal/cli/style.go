package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/logic"
)

const ESCAPE rune = '\033'
const (
	STYLE_NORMAL         uint = 0
	STYLE_BOLD           uint = 1
	STYLE_DIM            uint = 2
	STYLE_ITALIC         uint = 3
	STYLE_UNDERLINE      uint = 4
	COLOR_BLACK          uint = 30
	COLOR_RED            uint = 31
	COLOR_GREEN          uint = 32
	COLOR_YELLOW         uint = 33
	COLOR_BLUE           uint = 34
	COLOR_MAGENTA        uint = 35
	COLOR_CYAN           uint = 36
	COLOR_WHITE          uint = 37
	COLOR_BRIGHT_BLACK   uint = 90
	COLOR_BRIGHT_RED     uint = 91
	COLOR_BRIGHT_GREEN   uint = 92
	COLOR_BRIGHT_YELLOW  uint = 93
	COLOR_BRIGHT_BLUE    uint = 94
	COLOR_BRIGHT_MAGENTA uint = 95
	COLOR_BRIGHT_CYAN    uint = 96
	COLOR_BRIGHT_WHITE   uint = 97
)

// Format a control sequence from a list of `uint` codes
func Codei(s ...uint) string {
	return fmt.Sprintf(
		"%c[%sm",
		ESCAPE,
		strings.Join(
			logic.Map(s, func(u uint) string { return strconv.Itoa(int(u)) }),
			";",
		),
	)
}

var FIN = Codei(0)

func ManagerResponsePrettier(flag logic.Bitflag) string {
	return logic.Match(flag, map[logic.Bitflag]string{
		git.ResponsePathNotFound:  Codei(STYLE_NORMAL, COLOR_RED) + " Path not found ",
		git.ResponseNotRepository: Codei(STYLE_NORMAL, COLOR_RED) + " Not a repository ",
		git.ResponseFetched:       Codei(STYLE_BOLD, COLOR_GREEN) + " Fetched ",
		git.ResponsePulled:        Codei(STYLE_BOLD, COLOR_GREEN) + " Pulled ",
		git.ResponseUpdated:       Codei(STYLE_NORMAL, COLOR_GREEN) + " Updated ",
	}, Codei(STYLE_DIM, COLOR_RED)+" Unknown error ") + FIN
}
