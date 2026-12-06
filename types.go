package assign

import "fmt"

// MaxDimension is the largest number of rows or columns a solver accepts.
const MaxDimension = 2048

// EnumerateLimit is the largest side SolverEnumerate accepts.
const EnumerateLimit = 10

// Objective selects the smaller or the larger total.
type Objective int

const (
	// Min chooses the assignment with the smallest total.
	Min Objective = iota
	// Max chooses the assignment with the largest total.
	Max
)

// Solver is the rule that produces an assignment.
type Solver int

const (
	// Hungarian is the default exact solver.
	Hungarian Solver = iota
	// JonkerVolgenant is an exact solver that is usually faster on real batches.
	JonkerVolgenant
	// Auction is the Bertsekas auction, exact on these integers.
	Auction
	// Greedy takes the cheapest remaining pair.
	Greedy
	// GreedyByRow lets each row, in order, take its best free column.
	GreedyByRow
	// Enumerate checks every permutation of a small square.
	Enumerate
)

// All lists the solvers in comparison order.
var All = []Solver{Hungarian, JonkerVolgenant, Auction, Greedy, GreedyByRow, Enumerate}

// Guarantee says whether a total is optimal.
type Guarantee int

const (
	// Optimal means the total is the best possible for the objective.
	Optimal Guarantee = iota
	// Heuristic means the total follows a greedy rule.
	Heuristic
)

// IsExact reports whether the solver returns a best total.
func (s Solver) IsExact() bool {
	return s == Hungarian || s == JonkerVolgenant || s == Auction || s == Enumerate
}

// Guarantee reports what the solver promises about the total.
func (s Solver) Guarantee() Guarantee {
	if s.IsExact() {
		return Optimal
	}
	return Heuristic
}

// String is the short solver name.
func (s Solver) String() string {
	switch s {
	case Hungarian:
		return "Hungarian"
	case JonkerVolgenant:
		return "Jonker-Volgenant"
	case Auction:
		return "auction"
	case Greedy:
		return "greedy"
	case GreedyByRow:
		return "greedy by row"
	case Enumerate:
		return "enumerate"
	default:
		return "unknown"
	}
}

// String is "optimal" or "heuristic".
func (g Guarantee) String() string {
	if g == Optimal {
		return "optimal"
	}
	return "heuristic"
}

// Error is a table or a total the solvers refuse.
type Error struct {
	Reason  string
	message string
}

func (e *Error) Error() string { return e.message }

func errRagged(row, expected, found int) error {
	return &Error{
		Reason:  "ragged",
		message: fmt.Sprintf("row %d has %d columns; the matrix width is %d", row, found, expected),
	}
}

func errTooLarge(dimension int) error {
	return &Error{
		Reason:  "too_large",
		message: fmt.Sprintf("a side has %d entries; the limit is %d", dimension, MaxDimension),
	}
}

func errEnumerate(size int) error {
	return &Error{
		Reason:  "enumerate_limit",
		message: fmt.Sprintf("enumerate solves at most %d on a side; this matrix needs %d", EnumerateLimit, size),
	}
}

func errCost() error {
	return &Error{Reason: "cost_out_of_range", message: "a cost or an intermediate value does not fit in the solver"}
}

func errTotal() error {
	return &Error{Reason: "total_overflow", message: "the total does not fit in the cost type"}
}

func errSearch(solver Solver) error {
	return &Error{Reason: "search_limit", message: fmt.Sprintf("the %s solver stopped before an assignment", solver)}
}

// Assignment is the pairs chosen for one cost table.
type Assignment struct {
	pairs          [][2]int
	byRow          []int
	byCol          []int
	total          int64
	unassignedRows []int
	unassignedCols []int
	guarantee      Guarantee
	solver         Solver
}

// Pairs returns (row, column) pairs sorted by row.
func (a Assignment) Pairs() [][2]int {
	out := make([][2]int, len(a.pairs))
	copy(out, a.pairs)
	return out
}

// Total is the sum of the original costs of the chosen pairs.
func (a Assignment) Total() int64 { return a.total }

// ColumnFor returns the column assigned to row.
func (a Assignment) ColumnFor(row int) (int, bool) {
	if row < 0 || row >= len(a.byRow) || a.byRow[row] < 0 {
		return 0, false
	}
	return a.byRow[row], true
}

// RowFor returns the row assigned to column.
func (a Assignment) RowFor(column int) (int, bool) {
	if column < 0 || column >= len(a.byCol) || a.byCol[column] < 0 {
		return 0, false
	}
	return a.byCol[column], true
}

// UnassignedRows lists rows that received no column.
func (a Assignment) UnassignedRows() []int {
	out := make([]int, len(a.unassignedRows))
	copy(out, a.unassignedRows)
	return out
}

// UnassignedCols lists columns that received no row.
func (a Assignment) UnassignedCols() []int {
	out := make([]int, len(a.unassignedCols))
	copy(out, a.unassignedCols)
	return out
}

// Guarantee reports whether Total is optimal.
func (a Assignment) Guarantee() Guarantee { return a.guarantee }

// Solver is the rule that produced the assignment.
func (a Assignment) Solver() Solver { return a.solver }

// Len is the number of pairs.
func (a Assignment) Len() int { return len(a.pairs) }

// Ints wraps a dense integer table. Every cell is allowed.
func Ints(rows [][]int64) [][]*int64 {
	out := make([][]*int64, len(rows))
	for i, row := range rows {
		out[i] = make([]*int64, len(row))
		for j, value := range row {
			copied := value
			out[i][j] = &copied
		}
	}
	return out
}
