package taigi

import "testing"

func TestResolve(test *testing.T) {
	tags, err := LoadTags("../../data/embree_abbreviations.tsv")
	if err != nil {
		test.Fatal(err)
	}
	codes := func(cell string) []string {
		var out []string
		for _, tag := range tags.Resolve(cell) {
			out = append(out, tag.Code)
		}
		return out
	}
	if got := codes("N/Med"); len(got) != 2 || got[0] != "N" || got[1] != "Med" {
		test.Errorf("N/Med = %v", got)
	}
	if got := codes("Nu+M"); len(got) != 1 || got[0] != "Nu+M" {
		test.Errorf("Nu+M = %v", got)
	}
	if got := codes("N N"); len(got) != 1 {
		test.Errorf("duplicates kept: %v", got)
	}
	if got := codes("Zzz"); len(got) != 0 {
		test.Errorf("unknown code kept: %v", got)
	}
	for _, tag := range tags.Resolve("N") {
		if tag.English == "" || tag.Chinese == "" {
			test.Errorf("N has no label: %+v", tag)
		}
	}
}
