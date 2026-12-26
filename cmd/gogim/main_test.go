/*
# Gogim : system-wide Git repository manager.

main_test.go
*/
package main

import (
	"os"
	"testing"

	"github.com/detroix23/gogim/internal/git"
	"github.com/detroix23/gogim/internal/paths"
	"github.com/stretchr/testify/assert"
)

func TestRepositories1(t *testing.T) {
	data := paths.Get()
	t.Log("Repositories:", os.Getenv(paths.REPOSITORIES), data)
	paths.AddLocal("a.git", &data)
	paths.AddLocal("b.git", &data)
	t.Log("R:", data)
	t.Log("F:", string(paths.Format(&data)))
	paths.Save(&data)
}

func TestPaths1(t *testing.T) {
	paths_correct := []string{
		"./main.go", "main.go", "../../internal/git/git.go", "../../internal/logic",
		"../../internal/logic/", "/mnt/c",
	}
	paths_wrong := []string{
		"../main.go", "asdsad", "../../internal/logic/asdadsa", "/internal/logic",
	}
	for _, path := range paths_correct {
		assert.Equal(t, true, paths.PathExists(path), "Path:"+path)
		// t.Logf("- %s : %v\n", path, paths.PathExists(path))
	}
	for _, path := range paths_wrong {
		assert.Equal(t, false, paths.PathExists(path), "Path:"+path)
		// t.Logf("- %s : %v\n", path, paths.PathExists(path))
	}
}

func TestGit1(t *testing.T) {
	data := paths.Get()
	println("\n## Test : git.")
	out, err := git.GetVersion()
	t.Logf("Git version: %+v  error=%v\n", out, err)
	println("Repositorism : ")
	paths.IterLocals(
		&data,
		func(p string) { t.Logf("- %s .git=%v \n", p, git.IsRepository(p)) },
	)
}
