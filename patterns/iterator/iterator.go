// Package iterator walks a data source without exposing how it is stored,
// using Go's range-over-func iterators. The source here is a paged API.
package iterator

import "iter"

// Page is one response. An empty Next means it is the last.
type Page[T any] struct {
	Items []T
	Next  string
}

// All yields every item, fetching each page only when the loop reaches it. A
// fetch error is yielded once, as the last value.
func All[T any](fetch func(cursor string) (Page[T], error)) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for cursor := ""; ; {
			p, err := fetch(cursor)
			if err != nil {
				var zero T
				yield(zero, err)
				return
			}
			for _, it := range p.Items {
				if !yield(it, nil) {
					return // the caller broke out of its loop
				}
			}
			if p.Next == "" {
				return
			}
			cursor = p.Next
		}
	}
}
