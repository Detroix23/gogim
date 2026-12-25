package git

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"strings"

	"github.com/detroix23/gogim/internal/paths"
)

const GIT_EXECUTABLE string = "git"
const GIT_FOCUS_DIRECTORY string = "-C"
const GIT_FETCH string = "fetch"
const GIT_PULL string = "pull"
const GIT_IS_REPOSITORY string = "rev-parse"

type Version struct {
	major int
	minor int
	patch int
}

type Output struct {
	stdout []byte
	exit   int
}

// Returns the [GIT_EXECUTABLE] command.
func Command(args []string) *exec.Cmd {
	return exec.Command(GIT_EXECUTABLE, args...)
}

// Calls Git through [GIT_EXECUTABLE] with arguments `args`.
func Call(args []string) (Output, error) {
	command := Command(args)
	out, err := command.Output()
	if err != nil {
		return Output{stdout: out, exit: -1}, fmt.Errorf("(X) `exec` error while running `%s %v`", GIT_EXECUTABLE, args)
	} else {
		return Output{stdout: out, exit: command.ProcessState.ExitCode()}, err
	}
}

// Calls Git through [Call] but in a specified directory thanks to the
// [GIT_FOCUS_DIRECTORY] parameter (*e.g*: `git -C <path> <args>`)
func CallIn(path string, args ...string) (Output, error) {
	return Call(append([]string{GIT_FOCUS_DIRECTORY, path}, args...))
}

// Extract Git [Version] and returns an `error` if any error is caught.
func GetVersion() (Version, error) {
	out, err_exec := Call([]string{"--version"})
	if err_exec != nil {
		return Version{}, err_exec
	} else {
		words := strings.FieldsFunc(
			strings.Trim(string(out.stdout), " \n\r"),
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
		return Version{major: major, minor: minor, patch: patch},
			errors.Join(err_major, err_minor, err_patch)
	}
}

// Check if `path` is a Git repository.
// Uses [GIT_IS_REPOSITORY] arguments and reads exit code.
func IsRepository(path string) bool {
	if !paths.PathExists(path) {
		return false
	}
	out, err := CallIn(path, GIT_IS_REPOSITORY)
	return out.exit == 0 && err == nil
}

func Pull(path string) (Output, error) {
	return CallIn(path, GIT_PULL)
}

func Fetch(path string) (Output, error) {
	return CallIn(path, GIT_FETCH)
}
