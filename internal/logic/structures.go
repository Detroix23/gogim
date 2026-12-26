package logic

// Expressive functional conditional `if-else`.
func Ternary[T any](condition bool, success func() T, fail func() T) T {
	if condition {
		return success()
	} else {
		return fail()
	}
}

// Expressive functional switch statement, matching `d` with cases `m`, defaults to `d`.
func MatchF[I comparable, T any](i I, m map[I]T, d T) T {
	if t, ok := m[i]; ok {
		return t
	} else {
		return d
	}
}

// Integer fast exponentiation of `x^n`
// Assumption: n >= 0
func Pow(x int, n int) int {
	if n == 0 {
		return 1
	}
	if n == 1 {
		return x
	}
	y := Pow(x, n/2)
	if n%2 == 0 {
		return y * y
	}
	return x * y * y
}

type Slice[T any] []T

// Update `slice` by adding an `element` to its end.
func push[T any](slice *[]T, element T) []T {
	*slice = append(*slice, element)
	return *slice
}

// Update `slice` by adding an `element` to its end.
func (slice *Slice[T]) push(element T) []T {
	*slice = append(*slice, element)
	return *slice
}

// Concatenates naively in order slices `a` and `b`.
func concatenate[T any](a []T, b []T) []T {
	return append(a, b...)
}

// Create a new slice from `s` with `f` such as `{f(s[0]), f(s[1]), ..., f(s[n])}`
func Map[T any, S any](s []S, f func(p S) T) []T {
	l := make([]T, len(s))
	for i, p := range s {
		l[i] = f(p)
	}
	return l
}

// Apply `f`, a function that returns nothing, on every element of `s`.
func Iter[T any](s []T, f func(p T)) {
	for _, p := range s {
		f(p)
	}
}
