package interfacesegregation

import "testing"

type snapshot map[string]int

func (s snapshot) Stock(item string) int { return s[item] }

type inventory struct{ snapshot }

func (i inventory) SetStock(item string, n int) { i.snapshot[item] = n }

func TestReaderOnly(t *testing.T) {
	data := snapshot{"tea": 3}
	if got := Report(data, "tea"); got != "tea: 3" {
		t.Fatal(got)
	}
	var store Store = inventory{data}
	Update(store, "tea", 5)
	if got := Report(store, "tea"); got != "tea: 5" {
		t.Fatal(got)
	}
}
