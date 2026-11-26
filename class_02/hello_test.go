package hello

import (
	"testing"
)

func assertEqualSlices(t *testing.T, got, want []string) {
	t.Helper()

	if len(got) != len(want) {
		t.Fatalf("wanted %d items, but got %d", len(want), len(got))
	}

	for idx := range got {
		if got[idx] != want[idx] {
			t.Errorf("at index %d: wanted %s but got %s", idx, want[idx], got[idx])
		}
	}
}

func TestSayHello(t *testing.T) {
	want := []string{"hello brock", "hello jason", "hello brook"}

	got := Say("brock", "jason", "brook")
	assertEqualSlices(t, got, want)
}

func TestSayHelloWithSubtests(t *testing.T) {
	subtests := []struct {
		names   []string
		results []string
	}{
		{
			names:   []string{"jason", "brock", "ronda"},
			results: []string{"hello jaso", "hello brock", "hello ronda"},
		},
	}
	for _, st := range subtests {
		want := st.results
		got := Say(st.names...)
		assertEqualSlices(t, got, want)
	}
}
