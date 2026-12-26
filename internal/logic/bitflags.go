package logic

import "strings"

// Bitflags : see https://yourbasic.org/golang/bitmask-flag-set-clear/

type bitflag uint32

const NONE = bitflag(0)
const SEPARATOR = "|"

func GetMaxBitflag(bs []bitflag) bitflag {
	return bitflag(Pow(2, len(bs)))
}

// Returns a new bitmask with `a` and `b` toggled.
func (a bitflag) Set(b bitflag) bitflag { return a | b }

// Returns a new bitmask of `a` cleared of `b`.
func (a bitflag) Remove(b bitflag) bitflag { return a &^ b }

// Returns a new bitmask of `a` where bits are inverted according to `b`.
func (a bitflag) Toggle(b bitflag) bitflag { return a ^ b }

// Returns if `a` has `b` flags.
func (a bitflag) Has(b bitflag) bool { return a&b != 0 }

func (a bitflag) ToSlice(maximum bitflag) (s []bitflag) {
	for i := maximum; i > 0; i /= 2 {
		if a.Has(i) {
			push(&s, i)
		}
	}
	return
}

func (a bitflag) ToString(maximum bitflag, formatter func(b bitflag) string) string {
	return strings.Join(Map(a.ToSlice(maximum), formatter), SEPARATOR)
}
