package logic

// Expressive conditional `if-else`.
func Ternary[T any](condition bool, success func() T, fail func() T) T {
	if condition {
		return success()
	} else {
		return fail()
	}
}

func push[T any](slice *[]T, element T) []T {
	*slice = append(*slice, element)
	return *slice
}
