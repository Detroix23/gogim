package logic

import "strings"

// Bitflags : see https://yourbasic.org/golang/bitmask-flag-set-clear/

type Bitflag uint

type Bitflags interface {
	Get() uint
	Set() Bitflags
	Remove() Bitflags
	Toggle() Bitflags
	Has() Bitflags
	ToString(maximum Bitflag, formatter func(b Bitflag) string) string
}

const NONE = Bitflag(0)
const SEPARATOR = "|"

func GetMaxBitflag(bs []Bitflag) Bitflag {
	return Bitflag(Pow(2, len(bs)))
}

// Implement `Get` of [Bitflags] for [Bitflag]
func (a Bitflag) Get() Bitflag { return a }

// Returns a new bitmask with `a` and `b` toggled.
func (a Bitflag) Set(b Bitflag) Bitflag { return a | b }

// Returns a new bitmask of `a` cleared of `b`.
func (a Bitflag) Remove(b Bitflag) Bitflag { return a &^ b }

// Returns a new bitmask of `a` where bits are inverted according to `b`.
func (a Bitflag) Toggle(b Bitflag) Bitflag { return a ^ b }

// Returns if `a` has `b` flags.
func (a Bitflag) Has(b Bitflag) bool { return a&b != 0 }

func (a Bitflag) ToSlice(maximum Bitflag) (s []Bitflag) {
	for i := maximum; i > 0; i /= 2 {
		if a.Has(i) {
			Push(&s, i)
		}
	}
	return
}

// Formats any combination of [Bitflags], with `formatter` giving a string for a single bitflag.
func (a Bitflag) ToString(maximum Bitflag, formatter func(b Bitflag) string) string {
	return strings.Join(Map(a.ToSlice(maximum), formatter), SEPARATOR)
}
