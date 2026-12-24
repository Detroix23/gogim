package logic

// Expressive conditional `if-else`.
func Ternary[T any](condition bool, success func() T, fail func() T) T {
	if condition {
		return success()
	} else {
		return fail()
	}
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
