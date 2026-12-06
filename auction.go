package assign

func auction(cost []int64, n int) ([]int, error) {
	if n == 0 {
		return []int{}, nil
	}
	if n == 1 {
		return []int{0}, nil
	}
	scale := int64(n + 1)
	benefit := make([]int64, n*n)
	for index, value := range cost {
		scaled, err := mul64(value, -scale)
		if err != nil {
			return nil, err
		}
		benefit[index] = scaled
	}
	maxBenefit := benefit[0]
	minBenefit := benefit[0]
	for _, value := range benefit[1:] {
		if value > maxBenefit {
			maxBenefit = value
		}
		if value < minBenefit {
			minBenefit = value
		}
	}
	epsilon, err := sub64(maxBenefit, minBenefit)
	if err != nil {
		return nil, err
	}
	if epsilon < 1 {
		epsilon = 1
	}
	price := make([]int64, n)
	cap := n*n*n*200 + 10000
	steps := 0
	for {
		owner := make([]int, n)
		columnOfRow := make([]int, n)
		unassigned := make([]bool, n)
		for i := range owner {
			owner[i] = none
			columnOfRow[i] = none
			unassigned[i] = true
		}
		for {
			row := none
			for i, free := range unassigned {
				if free {
					row = i
					break
				}
			}
			if row == none {
				break
			}
			steps++
			if steps > cap {
				return nil, errSearch(Auction)
			}
			bestColumn := 0
			bestValue, err := sub64(benefit[row*n], price[0])
			if err != nil {
				return nil, err
			}
			var secondValue int64
			secondSet := false
			for column := 1; column < n; column++ {
				value, err := sub64(benefit[row*n+column], price[column])
				if err != nil {
					return nil, err
				}
				if value > bestValue || (value == bestValue && column < bestColumn) {
					secondValue = bestValue
					secondSet = true
					bestValue = value
					bestColumn = column
				} else if !secondSet || value > secondValue {
					secondValue = value
					secondSet = true
				}
			}
			if !secondSet {
				return nil, errSearch(Auction)
			}
			gap, err := sub64(bestValue, secondValue)
			if err != nil {
				return nil, err
			}
			increment, err := add64(gap, epsilon)
			if err != nil {
				return nil, err
			}
			next, err := add64(price[bestColumn], increment)
			if err != nil {
				return nil, err
			}
			price[bestColumn] = next
			previous := owner[bestColumn]
			if previous != none {
				unassigned[previous] = true
				columnOfRow[previous] = none
			}
			owner[bestColumn] = row
			columnOfRow[row] = bestColumn
			unassigned[row] = false
		}
		for _, column := range columnOfRow {
			if column == none {
				return nil, errSearch(Auction)
			}
		}
		if epsilon == 1 {
			return columnOfRow, nil
		}
		epsilon /= 4
		if epsilon < 1 {
			epsilon = 1
		}
	}
}
