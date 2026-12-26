// Test `logic` package.
package logic

import (
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	A Bitflag = 1 << iota
	B
	C
	D
	E
	F
	G
	H
)

var FLAGS []Bitflag = []Bitflag{A, B, C, D, E, F, G, H}
var FLAGS_MAX Bitflag = GetMaxBitflag(FLAGS)

func (a Bitflag) formatABC() string {
	return Match(a, map[Bitflag]string{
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

// Format **un-combined** Bitflag.
func formatABC(a Bitflag) string {
	return a.formatABC()
}

// Format to string any combination of Bitflag.
func bitflagToString(a Bitflag) string {
	if a > FLAGS_MAX {
		return "? (" + strconv.Itoa(int(a)) + ")"
	} else {
		return a.ToString(FLAGS_MAX, formatABC)
	}
}

func TestBitflagsDefinition(t *testing.T) {
	for i := 0; i < 8; i++ {
		if int(FLAGS[i]) != Pow(2, i) {
			t.Errorf("Flag not power of two : FLAG[%v] = %v != %v", i, FLAGS[i], Pow(2, i))
		}
	}

	for i := 0; i <= 10; i++ {
		t.Logf("- %v : %v", Pow(2, i), Bitflag(Pow(2, i)).formatABC())
	}
}

func shouldHave(t *testing.T, a Bitflag, bs []Bitflag) {
	e := Map(bs, bitflagToString)
	Iter(FLAGS, func(b Bitflag) {
		if slices.Contains(bs, b) {
			if !a.Has(b) {
				t.Errorf(
					"%v should have %v. However, has not %v",
					bitflagToString(a),
					e,
					bitflagToString(b),
				)
			}
		} else if a.Has(b) {
			t.Errorf(
				"%v should have no members except %v. However, has %v",
				bitflagToString(a),
				e,
				bitflagToString(b),
			)
		}
	})
}

func TestBitflagsMembership1(t *testing.T) {
	b1 := NONE
	shouldHave(t, b1, []Bitflag{})

	b2 := NONE.Set(A)
	shouldHave(t, b2, []Bitflag{A})

	b2 = A
	shouldHave(t, b2, []Bitflag{A})

	b3 := A | B
	shouldHave(t, b3, []Bitflag{A, B, A | B})

	b3 = (A | C | B).Remove(C)
	shouldHave(t, b3, []Bitflag{A, B, A | B})

	b3 = A.Set(B)
	shouldHave(t, b3, []Bitflag{A, B, A | B})

	b3 = A.Set(B).Set(B)
	shouldHave(t, b3, []Bitflag{A, B, A | B})
}

func TestBitflagsFormat(t *testing.T) {
	assert.Equal(t, "", bitflagToString(NONE))
	assert.Equal(t, "A", bitflagToString(A))
	assert.Equal(t, "B", bitflagToString(B))
	assert.Equal(t, "C", bitflagToString(C))
	assert.Equal(t, "B|A", bitflagToString(A|B))
	assert.Equal(t, "B|A", bitflagToString(A.Set(B)))
	assert.Equal(t, "C|B|A", bitflagToString(A|B|C))
	assert.Equal(t, "C|B|A", bitflagToString(A|C|C|B|C))
	assert.Equal(t, "D|C|A", bitflagToString(A|C|D))
	assert.Equal(t, "H|G|F|E|D|C|B|A", bitflagToString(A|B|C|D|E|F|G|H))
	assert.Equal(t, "? (1231231313)", bitflagToString(1231231313))
}
