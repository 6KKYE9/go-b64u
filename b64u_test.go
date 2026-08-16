package b64u

import (
	"strings"
	"testing"
)

func TestRoundtrip(t *testing.T) {
	cases := []string{"hello world", "a/b+c=d", "中文也行吗?", "line1\nline2"}
	for _, c := range cases {
		enc := Encode(c)
		// URL-safe 不应出现 + / =
		if strings.ContainsAny(enc, "+/=") {
			t.Errorf("Encode(%q)=%q contains unsafe char", c, enc)
		}
		dec, err := Decode(enc)
		if err != nil {
			t.Fatalf("Decode err: %v", err)
		}
		if dec != c {
			t.Errorf("roundtrip=%q want %q", dec, c)
		}
	}
}
