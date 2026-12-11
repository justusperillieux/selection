package selection

import "testing"

// NFR-SEL-01
func FuzzRankDeterministic(f *testing.F) {
	f.Add("a", "b")
	f.Fuzz(func(t *testing.T, first, second string) {
		if first == "" || second == "" || first == second {
			t.Skip()
		}
		candidates := []Candidate[int]{{ID: first}, {ID: second}}
		left, err := Rank(candidates, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		candidates[0], candidates[1] = candidates[1], candidates[0]
		right, err := Rank(candidates, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		for index := range left {
			if left[index].Candidate.ID != right[index].Candidate.ID {
				t.Fatalf("rankings differ: %+v %+v", left, right)
			}
		}
	})
}
