package assign

type cell struct {
	cost int64
	row  int
	col  int
}

func greedyGlobal(rows, cols int, original []int64, allowed []bool, objective Objective) []int {
	cells := make([]cell, 0, rows*cols)
	for row := 0; row < rows; row++ {
		for col := 0; col < cols; col++ {
			if allowed[row*cols+col] {
				cells = append(cells, cell{original[row*cols+col], row, col})
			}
		}
	}
	if objective == Min {
		sortMin(cells)
	} else {
		sortMax(cells)
	}
	rowUsed := make([]bool, rows)
	colUsed := make([]bool, cols)
	chosen := make([]int, rows)
	for i := range chosen {
		chosen[i] = -1
	}
	for _, item := range cells {
		if !rowUsed[item.row] && !colUsed[item.col] {
			rowUsed[item.row] = true
			colUsed[item.col] = true
			chosen[item.row] = item.col
		}
	}
	return chosen
}

func sortMin(cells []cell) {
	for i := 1; i < len(cells); i++ {
		item := cells[i]
		j := i
		for j > 0 && beforeMin(item, cells[j-1]) {
			cells[j] = cells[j-1]
			j--
		}
		cells[j] = item
	}
}

func beforeMin(a, b cell) bool {
	if a.cost != b.cost {
		return a.cost < b.cost
	}
	if a.row != b.row {
		return a.row < b.row
	}
	return a.col < b.col
}

func sortMax(cells []cell) {
	for i := 1; i < len(cells); i++ {
		item := cells[i]
		j := i
		for j > 0 && beforeMax(item, cells[j-1]) {
			cells[j] = cells[j-1]
			j--
		}
		cells[j] = item
	}
}

func beforeMax(a, b cell) bool {
	if a.cost != b.cost {
		return a.cost > b.cost
	}
	if a.row != b.row {
		return a.row < b.row
	}
	return a.col < b.col
}

func greedyByRow(rows, cols int, original []int64, allowed []bool, objective Objective) []int {
	colUsed := make([]bool, cols)
	chosen := make([]int, rows)
	for i := range chosen {
		chosen[i] = -1
	}
	for row := 0; row < rows; row++ {
		bestCol := -1
		var bestCost int64
		found := false
		for col := 0; col < cols; col++ {
			if colUsed[col] || !allowed[row*cols+col] {
				continue
			}
			cost := original[row*cols+col]
			replace := !found
			if found && objective == Min {
				replace = cost < bestCost || (cost == bestCost && col < bestCol)
			}
			if found && objective == Max {
				replace = cost > bestCost || (cost == bestCost && col < bestCol)
			}
			if replace {
				found = true
				bestCost = cost
				bestCol = col
			}
		}
		if found {
			colUsed[bestCol] = true
			chosen[row] = bestCol
		}
	}
	return chosen
}
