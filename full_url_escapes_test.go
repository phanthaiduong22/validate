package validate

import "testing"

func TestFullURLEscapes(t *testing.T) {
	for _, tc := range []struct {
		path string
		want bool
	}{
		{"/a%", false},
		{"/%zz", false},
		{"/a%20b", true},
	} {
		if IsFullURL("https://example.org"+tc.path) != tc.want {
			t.Errorf("unexpected result for %q", tc.path)
		}
	}
}
