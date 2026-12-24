package logic

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"
)

const GIT_EXECUTABLE string = "git"
const GIT_FOCUS_DIRECTORY string = "-C"

type Version struct {
	major int
	minor int
	patch int
}

// Calls Git through [GIT_EXECUTABLE] with arguments `args`.
func Call(args []string) ([]byte, error) {
	out, err := exec.Command(GIT_EXECUTABLE, args...).Output()
	if err != nil {
		return out, fmt.Errorf("(X) `exec` error while running `%s %v`", GIT_EXECUTABLE, args)
	} else {
		return out, err
	}
}

// Calls Git through [Call] but in a specified directory thanks to the
// [GIT_FOCUS_DIRECTORY] parameter (*e.g*: `git -C <path>`)
func CallIn(path string, args ...string) ([]byte, error) {
	return Call(concatenate([]string{GIT_FOCUS_DIRECTORY, path}, args))
}

// Extract Git [Version], panics if any error is caught.
func GetVersion() (Version, error) {
	out, err_exec := Call([]string{"--version"})
	if err_exec != nil {
		return Version{}, err_exec
	} else {
		words := strings.FieldsFunc(
			strings.Trim(string(out), " \n\r"),
			func(r rune) bool { return slices.Contains([]rune{'.', ' '}, r) },
		)
		if len(words) < 3 {
			return Version{}, fmt.Errorf(
				"(X) GetVersion() When parsing, didn't get enough words=%v", words,
			)
		}
		patch, err_patch := strconv.Atoi(words[len(words)-1])
		minor, err_minor := strconv.Atoi(words[len(words)-2])
		major, err_major := strconv.Atoi(words[len(words)-3])
		var err error
		if err_major != nil || err_minor != nil || err_patch != nil {
			err = errors.Join(err_major, err_minor, err_patch)
		}
		return Version{major: major, minor: minor, patch: patch}, err
	}
}
