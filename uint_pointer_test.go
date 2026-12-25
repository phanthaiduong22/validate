package validate

import "testing"

func TestUintPointer(t *testing.T) {
	n, neg := uint(3), -1
	for _, tc := range []struct {
		input any
		want  bool
	}{{&n, true}, {&neg, false}, {(*uint)(nil), false}} {
		if IsUint(tc.input) != tc.want {
			t.Errorf("IsUint(%v) want %v", tc.input, tc.want)
		}
	}
}
