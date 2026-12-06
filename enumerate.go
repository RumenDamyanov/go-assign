package assign

func enumerate(cost []int64, n int) ([]int, error) {
	if n > EnumerateLimit {
		return nil, errEnumerate(n)
	}
	search := &permSearch{cost: cost, n: n, remaining: make([]int, n), assign: make([]int, n), best: make([]int, n), bestCost: int64(^uint64(0) >> 1)}
	for i := 0; i < n; i++ {
		search.remaining[i] = i
	}
	if err := search.walk(0); err != nil {
		return nil, err
	}
	if !search.found {
		return nil, errSearch(Enumerate)
	}
	return search.best, nil
}

type permSearch struct {
	cost      []int64
	n         int
	remaining []int
	assign    []int
	best      []int
	bestCost  int64
	found     bool
}

func (s *permSearch) walk(row int) error {
	if row == s.n {
		var sum int64
		for index, column := range s.assign[:s.n] {
			next, err := add64(sum, s.cost[index*s.n+column])
			if err != nil {
				return err
			}
			sum = next
		}
		if !s.found || sum < s.bestCost {
			s.bestCost = sum
			copy(s.best, s.assign)
			s.found = true
		}
		return nil
	}
	for index := 0; index < len(s.remaining); index++ {
		column := s.remaining[index]
		s.remaining = append(s.remaining[:index], s.remaining[index+1:]...)
		s.assign[row] = column
		if err := s.walk(row + 1); err != nil {
			return err
		}
		s.remaining = append(s.remaining, 0)
		copy(s.remaining[index+1:], s.remaining[index:])
		s.remaining[index] = column
	}
	return nil
}
