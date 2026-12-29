package typeswitch

import "testing"

func TestText(t *testing.T) {
	for _, v := range []any{"go", []byte("go")} {
		if got, err := Text(v); err != nil || got != "go" {
			t.Fatal(got, err)
		}
	}
	if got, err := Text(nil); err != nil || got != "" {
		t.Fatal(got, err)
	}
	if _, err := Text(42); err == nil {
		t.Fatal("expected unsupported type")
	}
}
