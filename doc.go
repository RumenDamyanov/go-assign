// Package assign solves the linear assignment problem.
//
// A call takes a rectangular cost table and returns row-column pairs plus
// their total. Nil cells are forbidden. The caller decides what a row and a
// column mean. One call is one batch.
//
// The same totals are produced by rumenx/php-assign and the rumenx-assign
// Rust crate.
package assign
