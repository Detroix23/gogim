package logic

import "fmt"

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
