package assign

func hungarian(cost []int64, n int) ([]int, error) {
	if n == 0 {
		return []int{}, nil
	}
	const inf int64 = 1 << 62
	u := make([]int64, n+1)
	v := make([]int64, n+1)
	p := make([]int, n+1)
	way := make([]int, n+1)
	for row := 1; row <= n; row++ {
		p[0] = row
		column := 0
		slack := make([]int64, n+1)
		for i := range slack {
			slack[i] = inf
		}
		used := make([]bool, n+1)
		for {
			used[column] = true
			current := p[column]
			delta := inf
			next := 0
			for candidate := 1; candidate <= n; candidate++ {
				if used[candidate] {
					continue
				}
				cell := cost[(current-1)*n+(candidate-1)]
				reduced, err := sub64(cell, u[current])
				if err != nil {
					return nil, err
				}
				reduced, err = sub64(reduced, v[candidate])
				if err != nil {
					return nil, err
				}
				if reduced < slack[candidate] {
					slack[candidate] = reduced
					way[candidate] = column
				}
				if slack[candidate] < delta {
					delta = slack[candidate]
					next = candidate
				}
			}
			for index := 0; index <= n; index++ {
				if used[index] {
					sum, err := add64(u[p[index]], delta)
					if err != nil {
						return nil, err
					}
					u[p[index]] = sum
					diff, err := sub64(v[index], delta)
					if err != nil {
						return nil, err
					}
					v[index] = diff
				} else {
					diff, err := sub64(slack[index], delta)
					if err != nil {
						return nil, err
					}
					slack[index] = diff
				}
			}
			column = next
			if p[column] == 0 {
				break
			}
		}
		for {
			previous := way[column]
			p[column] = p[previous]
			column = previous
			if column == 0 {
				break
			}
		}
	}
	rowToColumn := make([]int, n)
	for column, row := range p {
		if column == 0 {
			continue
		}
		if row == 0 || row > n {
			return nil, errSearch(Hungarian)
		}
		rowToColumn[row-1] = column - 1
	}
	return rowToColumn, nil
}
