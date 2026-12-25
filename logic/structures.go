package logic

import (
	"fmt"
	"os"
)

const PERMISSION_WRITE os.FileMode = 0644

// Expressive conditional `if-else`.
func Ternary[T any](condition bool, success func() T, fail func() T) T {
	if condition {
		return success()
	} else {
		return fail()
	}
}

// Returns only the error from a couple value-error.
func ExtractError[V any, E error](_ V, e E) E {
	return e
}

// Returns `v` if no error, else panics `e`.
func Unwrap[V any](v V, e error) V {
	if e != nil {
		panic(fmt.Errorf("(X) `Unwrap` error : %v (%#v)", e, e))
	}
	return v
}

func CheckError(err error) {
	if err != nil {
		println("(X) CheckError() caught : ")
		panic(err)
	}
}

func PathExists(path string) bool {
	return !os.IsNotExist(ExtractError(os.Stat(path)))
}

func CreateEmptyFile(path string) error {
	return os.WriteFile(path, []byte{}, PERMISSION_WRITE)
}

// Update `slice` by adding an `element` to its end.
func push[T any](slice *[]T, element T) []T {
	*slice = append(*slice, element)
	return *slice
}

// Concatenates naively in order slices `a` and `b`.
func concatenate[T any](a []T, b []T) []T {
	return append(a, b...)
}
