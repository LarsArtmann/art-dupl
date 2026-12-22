package hash

import "testing"

// The size threshold is inclusive: a group whose files are exactly as large
// as the threshold is still a duplicate group. A survivor of the mutation run
// of 2026-12-22 asked for this test.
func TestFilterDuplicateGroupsKeepsAGroupOfExactlyTheThresholdSize(t *testing.T) {
	groups := map[string][]FileHash{
		"exact": {
			{Hash: "exact", Filename: "a.go", Size: 10},
			{Hash: "exact", Filename: "b.go", Size: 10},
		},
		"smaller": {
			{Hash: "smaller", Filename: "c.go", Size: 9},
			{Hash: "smaller", Filename: "d.go", Size: 9},
		},
	}

	dups := filterDuplicateGroups(groups, 10)

	if len(dups) != 1 || dups[0].Hash != "exact" {
		t.Fatalf("a group of exactly the threshold size is kept and a smaller one dropped: got %+v", dups)
	}
}
