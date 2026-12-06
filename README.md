# go-assign

[![CI](https://github.com/RumenDamyanov/go-assign/actions/workflows/ci.yml/badge.svg)](https://github.com/RumenDamyanov/go-assign/actions/workflows/ci.yml)
[![CodeQL](https://github.com/RumenDamyanov/go-assign/actions/workflows/github-code-scanning/codeql/badge.svg)](https://github.com/RumenDamyanov/go-assign/actions/workflows/github-code-scanning/codeql)
[![Dependabot](https://github.com/RumenDamyanov/go-assign/actions/workflows/dependabot/dependabot-updates/badge.svg)](https://github.com/RumenDamyanov/go-assign/actions/workflows/dependabot/dependabot-updates)
[![codecov](https://codecov.io/gh/RumenDamyanov/go-assign/branch/master/graph/badge.svg)](https://codecov.io/gh/RumenDamyanov/go-assign)
[![Go Reference](https://pkg.go.dev/badge/go.rumenx.com/assign.svg)](https://pkg.go.dev/go.rumenx.com/assign)

`go.rumenx.com/assign` solves the linear assignment problem. Pass a rectangular cost table and a solver. It returns row–column pairs and the total of those costs.

A nil cell is forbidden. The module does not know what a row or a column means. One call is one batch. The same totals are produced by [php-assign](https://github.com/RumenDamyanov/php-assign) and [rust-assign](https://github.com/RumenDamyanov/rust-assign).

## Install

Go 1.25 or newer.

```bash
go get go.rumenx.com/assign
```

## A batch

```go
costs := assign.Ints([][]int64{{8, 4, 7}, {5, 9, 6}, {6, 3, 5}})
optimal, err := assign.Minimize(costs, assign.Hungarian)
// total 14, pairs (0,1), (1,0), (2,2)
greedy, err := assign.Minimize(costs, assign.Greedy)
// total 15
```

`Hungarian`, `JonkerVolgenant`, `Auction`, and `Enumerate` agree on the total. `Greedy` takes the cheapest remaining pair. `GreedyByRow` walks rows in order. `Enumerate` accepts at most 10 on a side. A side longer than 2048 is rejected.

## Solvers

| Solver | Result |
| --- | --- |
| `Hungarian` | Best total. This is the usual choice. |
| `JonkerVolgenant` | Same best total, usually faster on real batches. |
| `Auction` | Same best total. Integer auction with epsilon scaling. |
| `Greedy` | Cheapest remaining pair. |
| `GreedyByRow` | Each row takes its best free column. |
| `Enumerate` | Best total by every permutation of a small square. |

## Development

```bash
make quality
make test-coverage
make wiki
```

## License

MIT. See [LICENSE.md](LICENSE.md).
