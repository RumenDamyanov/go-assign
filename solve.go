package assign

import "math"

type prepared struct {
	rows     int
	cols     int
	original []int64
	allowed  []bool
	matrix   []int64
	n        int
}

// Solve pairs rows with columns for one cost table.
//
// A nil cell is forbidden. Exact solvers agree on the total. Greedy solvers
// follow their own rule and report GuaranteeHeuristic.
func Solve(costs [][]*int64, objective Objective, solver Solver) (Assignment, error) {
	rows, cols, err := dimensions(costs)
	if err != nil {
		return Assignment{}, err
	}
	if rows > MaxDimension || cols > MaxDimension {
		dimension := rows
		if cols > dimension {
			dimension = cols
		}
		return Assignment{}, errTooLarge(dimension)
	}
	if rows == 0 || cols == 0 {
		return emptyAssignment(rows, cols, solver), nil
	}
	if solver == Enumerate && max(rows, cols) > EnumerateLimit {
		return Assignment{}, errEnumerate(max(rows, cols))
	}
	table, err := prepare(costs, objective, rows, cols)
	if err != nil {
		return Assignment{}, err
	}
	var square []int
	var partial []int
	switch solver {
	case Hungarian:
		square, err = hungarian(table.matrix, table.n)
	case JonkerVolgenant:
		square, err = jonker(table.matrix, table.n)
	case Auction:
		square, err = auction(table.matrix, table.n)
	case Enumerate:
		square, err = enumerate(table.matrix, table.n)
	case Greedy:
		partial = greedyGlobal(table.rows, table.cols, table.original, table.allowed, objective)
	case GreedyByRow:
		partial = greedyByRow(table.rows, table.cols, table.original, table.allowed, objective)
	default:
		return Assignment{}, errSearch(solver)
	}
	if err != nil {
		return Assignment{}, err
	}
	return finish(table, square, partial, solver)
}

// Minimize solves for the smallest total.
func Minimize(costs [][]*int64, solver Solver) (Assignment, error) {
	return Solve(costs, Min, solver)
}

// Maximize solves for the largest total.
func Maximize(costs [][]*int64, solver Solver) (Assignment, error) {
	return Solve(costs, Max, solver)
}

func dimensions(costs [][]*int64) (int, int, error) {
	if len(costs) == 0 {
		return 0, 0, nil
	}
	cols := len(costs[0])
	for row, line := range costs {
		if len(line) != cols {
			return 0, 0, errRagged(row, cols, len(line))
		}
	}
	return len(costs), cols, nil
}

func prepare(costs [][]*int64, objective Objective, rows, cols int) (prepared, error) {
	n := max(rows, cols)
	original := make([]int64, rows*cols)
	allowed := make([]bool, rows*cols)
	working := make([]*int64, rows*cols)
	var minCost int64 = math.MaxInt64
	var maxCost int64 = math.MinInt64
	any := false
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			cell := costs[row][col]
			if cell == nil {
				continue
			}
			raw := *cell
			minimized := raw
			var err error
			if objective == Max {
				minimized, err = neg64(raw)
				if err != nil {
					return prepared{}, err
				}
			}
			index := row*cols + col
			original[index] = raw
			allowed[index] = true
			copied := minimized
			working[index] = &copied
			if minimized < minCost {
				minCost = minimized
			}
			if minimized > maxCost {
				maxCost = minimized
			}
			any = true
		}
	}
	shift := int64(0)
	if any && minCost < 0 {
		shift = minCost
	}
	maxStored := int64(0)
	if any {
		var err error
		maxStored, err = sub64(maxCost, shift)
		if err != nil {
			return prepared{}, err
		}
	}
	product, err := mul64(maxStored, int64(n))
	if err != nil {
		return prepared{}, err
	}
	sentinel, err := add64(product, 1)
	if err != nil {
		return prepared{}, err
	}
	if sentinel >= math.MaxInt64/16 {
		return prepared{}, errCost()
	}
	matrix := make([]int64, n*n)
	for row := 0; row < n; row++ {
		for col := 0; col < n; col++ {
			if row < rows && col < cols {
				if working[row*cols+col] != nil {
					stored, err := sub64(*working[row*cols+col], shift)
					if err != nil {
						return prepared{}, err
					}
					matrix[row*n+col] = stored
				} else {
					matrix[row*n+col] = sentinel
				}
			}
		}
	}
	return prepared{rows, cols, original, allowed, matrix, n}, nil
}

func finish(table prepared, square, partial []int, solver Solver) (Assignment, error) {
	byRow := make([]int, table.rows)
	byCol := make([]int, table.cols)
	for i := range byRow {
		byRow[i] = -1
	}
	for i := range byCol {
		byCol[i] = -1
	}
	accept := func(row, col int) error {
		if row >= table.rows || col >= table.cols || !table.allowed[row*table.cols+col] {
			return nil
		}
		if byRow[row] >= 0 || byCol[col] >= 0 {
			return errSearch(solver)
		}
		byRow[row] = col
		byCol[col] = row
		return nil
	}
	if square != nil {
		for row, col := range square {
			if err := accept(row, col); err != nil {
				return Assignment{}, err
			}
		}
	} else {
		for row, col := range partial {
			if col >= 0 {
				if err := accept(row, col); err != nil {
					return Assignment{}, err
				}
			}
		}
	}
	pairs := make([][2]int, 0)
	var total int64
	for row, col := range byRow {
		if col < 0 {
			continue
		}
		pairs = append(pairs, [2]int{row, col})
		next, err := add64(total, table.original[row*table.cols+col])
		if err != nil {
			return Assignment{}, errTotal()
		}
		total = next
	}
	unassignedRows := make([]int, 0)
	unassignedCols := make([]int, 0)
	for row, col := range byRow {
		if col < 0 {
			unassignedRows = append(unassignedRows, row)
		}
	}
	for col, row := range byCol {
		if row < 0 {
			unassignedCols = append(unassignedCols, col)
		}
	}
	return Assignment{
		pairs:          pairs,
		byRow:          byRow,
		byCol:          byCol,
		total:          total,
		unassignedRows: unassignedRows,
		unassignedCols: unassignedCols,
		guarantee:      solver.Guarantee(),
		solver:         solver,
	}, nil
}

func emptyAssignment(rows, cols int, solver Solver) Assignment {
	unassignedRows := make([]int, rows)
	unassignedCols := make([]int, cols)
	for i := range unassignedRows {
		unassignedRows[i] = i
	}
	for i := range unassignedCols {
		unassignedCols[i] = i
	}
	byRow := make([]int, rows)
	byCol := make([]int, cols)
	for i := range byRow {
		byRow[i] = -1
	}
	for i := range byCol {
		byCol[i] = -1
	}
	return Assignment{
		byRow:          byRow,
		byCol:          byCol,
		unassignedRows: unassignedRows,
		unassignedCols: unassignedCols,
		guarantee:      solver.Guarantee(),
		solver:         solver,
	}
}
