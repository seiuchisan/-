package code

import "testing"

func TestGenerate(t *testing.T) {
	s, err := Generate()
	if err != nil {
		t.Fatal(err)
	}
	if !Valid(s) {
		t.Fatalf("invalid generated code: %s", s)
	}
}
