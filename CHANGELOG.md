# Changelog

## 0.1.0-beta.1

First beta of `go.rumenx.com/assign`.

- Solve a rectangular cost table with Hungarian, Jonker–Volgenant, auction, global greedy, greedy-by-row, or full enumeration.
- Exact solvers share one optimal total. Greedy solvers report a heuristic guarantee.
- A nil cell is forbidden. Extra rows and columns come back unassigned.
