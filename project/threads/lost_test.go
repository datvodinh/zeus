package threads

import "testing"

func TestMissedReportsARunLostOnTheSecondHeartbeatWithoutIt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		absent []bool
		want   []bool
	}{
		{"listed every time", []bool{false, false, false}, []bool{false, false, false}},
		{"one heartbeat without it is not enough", []bool{true}, []bool{false}},
		{"two in a row", []bool{true, true}, []bool{false, true}},
		{"listed in between starts the count again", []bool{true, false, true}, []bool{false, false, false}},
		{"lost once, then counted from nothing", []bool{true, true, true, true}, []bool{false, true, false, true}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			missing := map[string]int{}
			for i, absent := range c.absent {
				if got := missed(missing, "r_1", absent); got != c.want[i] {
					t.Fatalf("heartbeat %d: lost = %v, want %v", i+1, got, c.want[i])
				}
			}
		})
	}
}

func TestMissedCountsEachRunOnItsOwn(t *testing.T) {
	t.Parallel()
	missing := map[string]int{}
	if missed(missing, "r_1", true) || missed(missing, "r_2", true) {
		t.Fatal("a run was lost after one heartbeat because another run was absent too")
	}
	if !missed(missing, "r_1", true) {
		t.Fatal("r_1 was absent twice and is not lost")
	}
	if _, kept := missing["r_1"]; kept {
		t.Fatal("a lost run is still counted")
	}
	if missing["r_2"] != 1 {
		t.Fatalf("r_2 count = %d, want 1", missing["r_2"])
	}
}

func TestMissedForgetsARunThatIsListedAgain(t *testing.T) {
	t.Parallel()
	missing := map[string]int{}
	missed(missing, "r_1", true)
	missed(missing, "r_1", false)
	if len(missing) != 0 {
		t.Fatalf("still counting %v after the run was listed", missing)
	}
}
