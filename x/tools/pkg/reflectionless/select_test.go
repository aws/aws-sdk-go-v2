package reflectionless

import (
	"testing"
)

func TestSelectAndTargets(t *testing.T) {
	ss := []Struct{{Name: "A", Line: 2}, {Name: "B", Line: 5}}
	for _, tc := range []struct {
		mode, line string
		n          int
		bad        bool
	}{{"", "", 2, false}, {"struct", "3", 1, false}, {"struct", "bad", 1, false}, {"struct", "9", 0, true}, {"bad", "", 0, true}} {
		got, e := selectStructs(ss, tc.mode, tc.line)
		if (e != nil) != tc.bad || (!tc.bad && len(got) != tc.n) {
			t.Errorf("select: %#v %v", got, e)
		}
	}
	for _, tc := range []struct {
		s   string
		n   int
		bad bool
	}{{"", 1, false}, {"dynamodb, streams,dynamodb", 2, false}, {"bad", 0, true}, {",", 0, true}} {
		got, e := parseTargets(tc.s)
		if (e != nil) != tc.bad || (!tc.bad && len(got) != tc.n) {
			t.Errorf("targets: %#v %v", got, e)
		}
	}
}
