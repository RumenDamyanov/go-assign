package assign

import "math"

func add64(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b {
		return 0, errCost()
	}
	if b < 0 && a < math.MinInt64-b {
		return 0, errCost()
	}
	return a + b, nil
}

func sub64(a, b int64) (int64, error) {
	if b > 0 && a < math.MinInt64+b {
		return 0, errCost()
	}
	if b < 0 && a > math.MaxInt64+b {
		return 0, errCost()
	}
	return a - b, nil
}

func mul64(a, b int64) (int64, error) {
	if a == 0 || b == 0 {
		return 0, nil
	}
	product := a * b
	if product/b != a {
		return 0, errCost()
	}
	return product, nil
}

func neg64(a int64) (int64, error) {
	if a == math.MinInt64 {
		return 0, errCost()
	}
	return -a, nil
}
