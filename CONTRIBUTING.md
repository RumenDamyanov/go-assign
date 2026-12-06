# Contributing to go-assign

Thanks for helping with go-assign.

## Setup

1. Fork the repository.
2. Clone your fork.
3. Create a branch for the change.

Go 1.25 or newer is required.

## Tests and checks

```bash
make quality
make test-coverage
make wiki
```

An exact solver must return the same total as `Enumerate` on the tables in `assign_test.go`. The PHP package and the Rust crate keep those same totals.

## Pull requests

- Add tests for new behavior.
- Update the README and the wiki pages when the public API changes.
- Use a conventional commit such as `feat:`, `fix:`, `test:`, or `docs:`.

## Issues

Use the [GitHub issue tracker](https://github.com/RumenDamyanov/go-assign/issues). Include the Go version, the solver, and a small cost table.

## Code of Conduct

Be respectful and inclusive. See [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).
