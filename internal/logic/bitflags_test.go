// Test `logic` package.
package logic

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	A bitflag = 1 << iota
	B
	C
	D
	E
	F
	G
	H
)

var FLAGS []bitflag = []bitflag{A, B, C, D, E, F, G, H}
var FLAGS_MAX bitflag = GetMaxBitflag(FLAGS)

func (a bitflag) FormatABC() string {
	return MatchF(a, map[bitflag]string{
		NONE: "None (" + strconv.Itoa(int(NONE)) + ")",
		A:    "A",
		B:    "B",
		C:    "C",
		D:    "D",
		E:    "E",
		F:    "F",
		G:    "G",
		H:    "H",
	}, "? ("+strconv.Itoa(int(a))+")")
}

// Format **un-combined** bitflag.
func FormatABC(a bitflag) string {
	return a.FormatABC()
}

// Format to string any combination of bitflag.
func BitflagToString(a bitflag) string {
	if a > FLAGS_MAX {
		return "? (" + strconv.Itoa(int(a)) + ")"
	} else {
		return a.ToString(FLAGS_MAX, FormatABC)
	}
}

func TestBitflagsDefinition(t *testing.T) {
	for i := 0; i < 8; i++ {
		if int(FLAGS[i]) != Pow(2, i) {
			t.Errorf("Flag not power of two : FLAG[%v] = %v != %v", i, FLAGS[i], Pow(2, i))
		}
	}

	for i := 0; i <= 10; i++ {
		t.Logf("- %v : %v", Pow(2, i), bitflag(Pow(2, i)).FormatABC())
	}
}

func ShouldHave(t *testing.T, a bitflag, bs []bitflag) {
	e := Map(bs, BitflagToString)
	Iter(FLAGS, func(b bitflag) {
		if slices.Contains(bs, b) {
			if !a.Has(b) {
				t.Errorf(
					"%v should have %v. However, has not %v",
					BitflagToString(a),
					e,
					BitflagToString(b),
				)
			}
		} else if a.Has(b) {
			t.Errorf(
				"%v should have no members except %v. However, has %v",
				BitflagToString(a),
				e,
				BitflagToString(b),
			)
		}
	})
}

func TestBitflagsMembership1(t *testing.T) {
	b1 := NONE
	ShouldHave(t, b1, []bitflag{})

	b2 := NONE.Set(A)
	ShouldHave(t, b2, []bitflag{A})

	b2 = A
	ShouldHave(t, b2, []bitflag{A})

	b3 := A | B
	ShouldHave(t, b3, []bitflag{A, B, A | B})

	b3 = (A | C | B).Remove(C)
	ShouldHave(t, b3, []bitflag{A, B, A | B})

	b3 = A.Set(B)
	ShouldHave(t, b3, []bitflag{A, B, A | B})

	b3 = A.Set(B).Set(B)
	ShouldHave(t, b3, []bitflag{A, B, A | B})
}

func TestBitflagsFormat(t *testing.T) {
	assert.Equal(t, "", BitflagToString(NONE))
	assert.Equal(t, "A", BitflagToString(A))
	assert.Equal(t, "B", BitflagToString(B))
	assert.Equal(t, "C", BitflagToString(C))
	assert.Equal(t, "B|A", BitflagToString(A|B))
	assert.Equal(t, "B|A", BitflagToString(A.Set(B)))
	assert.Equal(t, "C|B|A", BitflagToString(A|B|C))
	assert.Equal(t, "C|B|A", BitflagToString(A|C|C|B|C))
	assert.Equal(t, "D|C|A", BitflagToString(A|C|D))
	assert.Equal(t, "H|G|F|E|D|C|B|A", BitflagToString(A|B|C|D|E|F|G|H))
	assert.Equal(t, "? (1231231313)", BitflagToString(1231231313))
}
