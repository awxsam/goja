package unistring

import "testing"

func TestString_AsUtf16(t *testing.T) {
	const str = "más"
	s := NewFromString(str)

	if b := s.AsUtf16(); len(b) != 4 || b[0] != BOM {
		t.Fatal(b)
	}

	if s.String() != str {
		t.Fatal(s)
	}
}

func TestFromUtf16AndAsUtf16EdgeCases(t *testing.T) {
	if got := FromUtf16(nil); got != "" {
		t.Fatalf("FromUtf16(nil) = %q, want empty", got)
	}
	if got := FromUtf16([]uint16{}); got != "" {
		t.Fatalf("FromUtf16([]uint16{}) = %q, want empty", got)
	}

	// 1-char non-ASCII round-trip: [BOM, 0x00e9] ("é")
	s := FromUtf16([]uint16{BOM, 0x00e9})
	if s.String() != "é" {
		t.Fatalf("FromUtf16([BOM, 0x00e9]).String() = %q, want %q", s.String(), "é")
	}
	gotUtf16 := s.AsUtf16()
	if len(gotUtf16) != 2 || gotUtf16[0] != BOM || gotUtf16[1] != 0x00e9 {
		t.Fatalf("AsUtf16() = %v, want [%#x, %#x]", gotUtf16, BOM, 0x00e9)
	}

	// ASCII strings must return nil from AsUtf16()
	for _, ascii := range []String{"", "a", "ab", "abcd", "hello world"} {
		if u := ascii.AsUtf16(); u != nil {
			t.Fatalf("String(%q).AsUtf16() = %v, want nil", string(ascii), u)
		}
	}
}
