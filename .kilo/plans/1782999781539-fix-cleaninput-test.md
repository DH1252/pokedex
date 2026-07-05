# Fix issues in `cleanInput` test and implementation

## Context

`repl_test.go:8-35` tests `cleanInput` expecting whitespace tokenization
(`" hello world "` -> `["hello","world"]`). Current `repl.go` `cleanInput`
splits on `\n` and trims, so `" hello world "` yields `["hello world"]` (one
element). The test would fail (length mismatch), and the test harness itself has
defects independent of the implementation.

## Problems found

### In `repl_test.go`

1. `reflect.DeepEqual(word, expectedWord)` compares two `string` values.
   Overkill: use `==`. Lets us drop the `reflect` import entirely.
2. Index-out-of-range risk: when `len(actual) > len(c.expected)` the length
   check reports an error but execution falls through into
   `for i := range actual { ... c.expected[i] }`, panicking on
   `c.expected[i]`. Element-wise comparison must only run when lengths match.

### In `repl.go` (root cause of the failing test)

3. `cleanInput` splits on `"\n"`, not on whitespace. A REPL command parser
   should lower-case and split on whitespace. `strings.Fields` handles runs of
   whitespace and leading/trailing spaces correctly, making the manual
   `strings.TrimSpace` loop unnecessary.

## Corrected code

### `repl.go`

```go
package main

import (
	"strings"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
```

### `repl_test.go`

```go
package main

import (
	"testing"
)

func TestCleanInput(t *testing.T) {
	cases := []struct {
		input    string
		expected []string
	}{
		{
			input:    " hello world ",
			expected: []string{"hello", "world"},
		},
		{
			input:    "hello world",
			expected: []string{"hello", "world"},
		},
	}
	for _, c := range cases {
		actual := cleanInput(c.input)
		if len(actual) != len(c.expected) {
			t.Errorf("cleanInput(%q) == %q, want %q", c.input, actual, c.expected)
			continue
		}
		for i := range actual {
			if actual[i] != c.expected[i] {
				t.Errorf("cleanInput(%q)[%d] == %q, want %q", c.input, i, actual[i], c.expected[i])
			}
		}
	}
}
```

## What was fixed and why

- Dropped `reflect` import; string equality uses `==` (clearer, idiomatic).
- Added `continue` after the length-mismatch error so the element loop is
  skipped, eliminating the potential out-of-range panic when slices differ in
  length.
- Improved the per-element error message to include the failing index.
- Replaced the `\n`-split + trim logic in `repl.go` with
  `strings.Fields(strings.ToLower(...))` so leading/trailing/multiple spaces
  and newlines all tokenize correctly, matching the test expectations.

## Validation

- `go test ./...` should pass with both cases.
- Edge cases to consider adding later (out of scope here): empty input,
  multiple spaces, tabs, mixed case, leading newline.
