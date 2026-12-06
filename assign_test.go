package assign

import (
	"math"
	"testing"
)

func TestDriverBalancing(t *testing.T) {
	eta := Ints([][]int64{{8, 4, 7}, {5, 9, 6}, {6, 3, 5}})
	optimal, err := Minimize(eta, Hungarian)
	if err != nil {
		t.Fatal(err)
	}
	if optimal.Total() != 14 || !samePairs(optimal.Pairs(), [][2]int{{0, 1}, {1, 0}, {2, 2}}) {
		t.Fatalf("hungarian %+v %d", optimal.Pairs(), optimal.Total())
	}
	greedy, err := Minimize(eta, Greedy)
	if err != nil {
		t.Fatal(err)
	}
	if greedy.Total() != 15 || !samePairs(greedy.Pairs(), [][2]int{{0, 2}, {1, 0}, {2, 1}}) {
		t.Fatalf("greedy %+v %d", greedy.Pairs(), greedy.Total())
	}
	byRow, err := Minimize(eta, GreedyByRow)
	if err != nil {
		t.Fatal(err)
	}
	if byRow.Total() != 14 {
		t.Fatal(byRow.Total())
	}
	if got := totals(t, eta, Min); got != 14 {
		t.Fatal(got)
	}
}

func TestGreedyMissesOptimum(t *testing.T) {
	costs := Ints([][]int64{{1, 2}, {2, 100}})
	if totals(t, costs, Min) != 4 {
		t.Fatal("exact")
	}
	greedy, _ := Minimize(costs, Greedy)
	byRow, _ := Minimize(costs, GreedyByRow)
	if greedy.Total() != 101 || byRow.Total() != 101 {
		t.Fatalf("%d %d", greedy.Total(), byRow.Total())
	}
}

func TestRectangularGreedyRules(t *testing.T) {
	costs := Ints([][]int64{{4, 1}, {3, 2}, {5, 0}})
	greedy, _ := Minimize(costs, Greedy)
	byRow, _ := Minimize(costs, GreedyByRow)
	if greedy.Total() != 3 || byRow.Total() != 4 || totals(t, costs, Min) != 3 {
		t.Fatalf("greedy %d byrow %d", greedy.Total(), byRow.Total())
	}
}

func TestForbiddenAndTaxiAndShift(t *testing.T) {
	a, b, c := int64(10), int64(12), int64(7)
	d, e, f := int64(9), int64(8), int64(15)
	g, h := int64(6), int64(11)
	orders := [][]*int64{{&a, nil, &b}, {&c, &d, &e}, {&f, &g, &h}}
	got, err := Minimize(orders, Hungarian)
	if err != nil || got.Total() != 24 || !samePairs(got.Pairs(), [][2]int{{0, 0}, {1, 2}, {2, 1}}) {
		t.Fatalf("%v %+v", err, got.Pairs())
	}
	taxis := Ints([][]int64{{4, 8, 6}, {9, 3, 7}})
	served, err := Minimize(taxis, Hungarian)
	if err != nil || served.Total() != 7 || !sameInts(served.UnassignedCols(), []int{2}) {
		t.Fatal(served.Total(), served.UnassignedCols(), err)
	}
	score := Ints([][]int64{{9, 2, 7}, {4, 8, 3}, {6, 5, 8}})
	shift, err := Maximize(score, Hungarian)
	if err != nil || shift.Total() != 25 {
		t.Fatal(shift.Total(), err)
	}
	if totals(t, score, Max) != 25 {
		t.Fatal("maximize")
	}
}

func TestClassicMachinesClinicWarehouse(t *testing.T) {
	setup := Ints([][]int64{{82, 83, 69, 92}, {77, 37, 49, 92}, {11, 69, 5, 86}, {8, 9, 98, 23}})
	jobs, err := Minimize(setup, Hungarian)
	if err != nil || jobs.Total() != 140 || !samePairs(jobs.Pairs(), [][2]int{{0, 2}, {1, 1}, {2, 0}, {3, 3}}) {
		t.Fatalf("%d %+v %v", jobs.Total(), jobs.Pairs(), err)
	}
	overtime := Ints([][]int64{{12, 30}, {18, 10}, {25, 8}})
	clinic, err := Minimize(overtime, JonkerVolgenant)
	if err != nil || clinic.Total() != 20 || !sameInts(clinic.UnassignedRows(), []int{1}) {
		t.Fatal(clinic.Total(), clinic.UnassignedRows(), err)
	}
	distance := Ints([][]int64{{4, 9, 2}, {8, 3, 7}, {6, 5, 1}})
	aisles, err := Minimize(distance, Auction)
	if err != nil || aisles.Total() != 8 {
		t.Fatal(aisles.Total(), err)
	}
}

func TestEdges(t *testing.T) {
	empty, err := Minimize(nil, Greedy)
	if err != nil || empty.Len() != 0 || empty.Total() != 0 {
		t.Fatal(err, empty.Len())
	}
	one := Ints([][]int64{{7}})
	solo, err := Minimize(one, Enumerate)
	if err != nil || solo.Total() != 7 {
		t.Fatal(err)
	}
	negative := Ints([][]int64{{-5, 1}, {0, -2}})
	minNeg, _ := Minimize(negative, Hungarian)
	maxNeg, _ := Maximize(negative, Auction)
	if minNeg.Total() != -7 || maxNeg.Total() != 1 {
		t.Fatalf("%d %d", minNeg.Total(), maxNeg.Total())
	}
	blocked := [][]*int64{{nil, nil}, {nil, nil}}
	none, err := Minimize(blocked, Hungarian)
	if err != nil || none.Len() != 0 {
		t.Fatal(err, none.Len())
	}
	ragged := Ints([][]int64{{1, 2}, {3}})
	if _, err := Minimize(ragged, Hungarian); err == nil || err.(*Error).Reason != "ragged" {
		t.Fatal(err)
	}
	wide := make([][]int64, 11)
	for i := range wide {
		wide[i] = []int64{5}
	}
	wide[4][0] = 1
	if _, err := Minimize(Ints(wide), Enumerate); err == nil || err.(*Error).Reason != "enumerate_limit" {
		t.Fatal(err)
	}
	kept, err := Minimize(Ints(wide), Hungarian)
	if err != nil || kept.Total() != 1 {
		t.Fatal(kept.Total(), err)
	}
	huge := Ints([][]int64{{math.MaxInt64 / 8}})
	if _, err := Minimize(huge, Hungarian); err == nil || err.(*Error).Reason != "cost_out_of_range" {
		t.Fatal(err)
	}
	half := int64(math.MinInt64/2 - 1)
	forced := Ints([][]int64{{half, half}, {half, half}})
	if _, err := Minimize(forced, Hungarian); err == nil || err.(*Error).Reason != "total_overflow" {
		t.Fatal(err)
	}
	fit := Ints([][]int64{{3, 5, 9}, {8, 7, 6}, {9, 2, 1}})
	fair, _ := Maximize(fit, Hungarian)
	senior, _ := Maximize(fit, GreedyByRow)
	if fair.Total() != 25 || senior.Total() != 19 {
		t.Fatalf("%d %d", fair.Total(), senior.Total())
	}
	scores := Ints([][]int64{{5, 5}, {1, 9}})
	tie, _ := Maximize(scores, Greedy)
	if tie.Total() != 14 || !samePairs(tie.Pairs(), [][2]int{{0, 0}, {1, 1}}) {
		t.Fatal(tie.Pairs(), tie.Total())
	}
}

func TestSolverNames(t *testing.T) {
	names := []string{"Hungarian", "Jonker-Volgenant", "auction", "greedy", "greedy by row", "enumerate"}
	for i, solver := range All {
		if solver.String() != names[i] {
			t.Fatal(solver.String())
		}
	}
	if Optimal.String() != "optimal" || Heuristic.String() != "heuristic" {
		t.Fatal("guarantee")
	}
}

func totals(t *testing.T, costs [][]*int64, objective Objective) int64 {
	t.Helper()
	solvers := []Solver{Hungarian, JonkerVolgenant, Auction, Enumerate}
	var expected int64
	for i, solver := range solvers {
		got, err := Solve(costs, objective, solver)
		if err != nil {
			t.Fatal(solver, err)
		}
		if i == 0 {
			expected = got.Total()
		} else if got.Total() != expected {
			t.Fatalf("%s total %d want %d", solver, got.Total(), expected)
		}
	}
	return expected
}

func samePairs(got, want [][2]int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}

func sameInts(got, want []int) bool {
	if len(got) != len(want) {
		return false
	}
	for i := range got {
		if got[i] != want[i] {
			return false
		}
	}
	return true
}
