package assign

const none = -1

func jonker(cost []int64, n int) ([]int, error) {
	if n == 0 {
		return []int{}, nil
	}
	price := make([]int64, n)
	rowColumn := make([]int, n)
	columnRow := make([]int, n)
	minimumCount := make([]int, n)
	for i := range rowColumn {
		rowColumn[i] = none
		columnRow[i] = none
	}
	for column := n - 1; column >= 0; column-- {
		bestRow := 0
		best := cost[column]
		for row := 1; row < n; row++ {
			value := cost[row*n+column]
			if value < best || (value == best && row < bestRow) {
				best = value
				bestRow = row
			}
		}
		price[column] = best
		minimumCount[bestRow]++
		if rowColumn[bestRow] == none {
			rowColumn[bestRow] = column
			columnRow[column] = bestRow
		}
	}
	if n >= 2 {
		for row := 0; row < n; row++ {
			if minimumCount[row] != 1 || rowColumn[row] == none {
				continue
			}
			column := rowColumn[row]
			delta := int64(^uint64(0) >> 1)
			for other := 0; other < n; other++ {
				if other == column {
					continue
				}
				reduced, err := sub64(cost[row*n+other], price[other])
				if err != nil {
					return nil, err
				}
				if reduced < delta {
					delta = reduced
				}
			}
			next, err := sub64(price[column], delta)
			if err != nil {
				return nil, err
			}
			price[column] = next
		}
		if err := rowReduction(cost, n, price, rowColumn, columnRow); err != nil {
			return nil, err
		}
	}
	for row := 0; row < n; row++ {
		if rowColumn[row] == none {
			if err := augment(cost, n, price, rowColumn, columnRow, row); err != nil {
				return nil, err
			}
		}
	}
	for _, column := range rowColumn {
		if column == none {
			return nil, errSearch(JonkerVolgenant)
		}
	}
	return rowColumn, nil
}

func rowReduction(cost []int64, n int, price []int64, rowColumn, columnRow []int) error {
	free := make([]int, 0)
	for row := 0; row < n; row++ {
		if rowColumn[row] == none {
			free = append(free, row)
		}
	}
	for pass := 0; pass < 2; pass++ {
		bids := 0
		for len(free) > 0 && bids < 2*n {
			bids++
			row := free[0]
			first, firstCost, second, secondCost, err := twoBest(cost, price, n, row)
			if err != nil {
				return err
			}
			tight := firstCost < secondCost
			take := first
			if !tight && columnRow[first] != none {
				take = second
			}
			if tight {
				gap, err := sub64(secondCost, firstCost)
				if err != nil {
					return err
				}
				next, err := sub64(price[first], gap)
				if err != nil {
					return err
				}
				price[first] = next
				take = first
			}
			previous := columnRow[take]
			if previous != none {
				rowColumn[previous] = none
			}
			rowColumn[row] = take
			columnRow[take] = row
			if previous == none {
				free = free[1:]
			} else if tight {
				free[0] = previous
			} else {
				free = append(free[1:], previous)
			}
		}
		_ = pass
	}
	return nil
}

func twoBest(cost, price []int64, n, row int) (int, int64, int, int64, error) {
	first := 0
	firstCost, err := sub64(cost[row*n], price[0])
	if err != nil {
		return 0, 0, 0, 0, err
	}
	second := 1
	secondCost, err := sub64(cost[row*n+1], price[1])
	if err != nil {
		return 0, 0, 0, 0, err
	}
	if secondCost < firstCost || (secondCost == firstCost && second < first) {
		first, second = second, first
		firstCost, secondCost = secondCost, firstCost
	}
	for column := 2; column < n; column++ {
		reduced, err := sub64(cost[row*n+column], price[column])
		if err != nil {
			return 0, 0, 0, 0, err
		}
		if reduced < firstCost || (reduced == firstCost && column < first) {
			second, secondCost = first, firstCost
			first, firstCost = column, reduced
		} else if reduced < secondCost || (reduced == secondCost && column < second) {
			second, secondCost = column, reduced
		}
	}
	return first, firstCost, second, secondCost, nil
}

func augment(cost []int64, n int, price []int64, rowColumn, columnRow []int, freeRow int) error {
	distance := make([]int64, n)
	for column := 0; column < n; column++ {
		value, err := sub64(cost[freeRow*n+column], price[column])
		if err != nil {
			return err
		}
		distance[column] = value
	}
	predecessor := make([]int, n)
	for i := range predecessor {
		predecessor[i] = freeRow
	}
	inTree := make([]bool, n)
	ready := make([]bool, n)
	readyColumns := make([]int, 0)
	end := none
	guard := 0
	for {
		guard++
		if guard > n*n+5 {
			return errSearch(JonkerVolgenant)
		}
		var level int64
		if len(readyColumns) == 0 {
			found := false
			for column, value := range distance {
				if inTree[column] {
					continue
				}
				if !found || value < level {
					level = value
					found = true
				}
			}
			if !found {
				return errSearch(JonkerVolgenant)
			}
			for column, value := range distance {
				if !inTree[column] && value == level {
					ready[column] = true
					readyColumns = append(readyColumns, column)
				}
			}
		} else {
			level = distance[readyColumns[0]]
		}
		freeColumn := none
		for _, column := range readyColumns {
			if columnRow[column] == none && (freeColumn == none || column < freeColumn) {
				freeColumn = column
			}
		}
		if freeColumn != none {
			end = freeColumn
			break
		}
		sortInts(readyColumns)
		column := readyColumns[0]
		readyColumns = readyColumns[1:]
		ready[column] = false
		inTree[column] = true
		row := columnRow[column]
		reducedHere, err := sub64(cost[row*n+column], price[column])
		if err != nil {
			return err
		}
		stop := false
		for other := 0; other < n; other++ {
			if inTree[other] || ready[other] {
				continue
			}
			reducedOther, err := sub64(cost[row*n+other], price[other])
			if err != nil {
				return err
			}
			sum, err := add64(distance[column], reducedOther)
			if err != nil {
				return err
			}
			candidate, err := sub64(sum, reducedHere)
			if err != nil {
				return err
			}
			if candidate < distance[other] {
				distance[other] = candidate
				predecessor[other] = row
				if candidate == level {
					if columnRow[other] == none {
						end = other
						stop = true
						break
					}
					ready[other] = true
					readyColumns = append(readyColumns, other)
				}
			}
		}
		if stop {
			break
		}
	}
	if end == none {
		return errSearch(JonkerVolgenant)
	}
	finalLevel := distance[end]
	for column := 0; column < n; column++ {
		if !inTree[column] {
			continue
		}
		diff, err := sub64(distance[column], finalLevel)
		if err != nil {
			return err
		}
		next, err := add64(price[column], diff)
		if err != nil {
			return err
		}
		price[column] = next
	}
	column := end
	for {
		row := predecessor[column]
		columnRow[column] = row
		previous := rowColumn[row]
		rowColumn[row] = column
		if row == freeRow {
			break
		}
		if previous == none {
			return errSearch(JonkerVolgenant)
		}
		column = previous
	}
	return nil
}

func sortInts(values []int) {
	for i := 1; i < len(values); i++ {
		item := values[i]
		j := i
		for j > 0 && item < values[j-1] {
			values[j] = values[j-1]
			j--
		}
		values[j] = item
	}
}
