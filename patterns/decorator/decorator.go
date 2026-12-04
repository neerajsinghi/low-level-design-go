// Package decorator adds behaviour around an interface by wrapping it. Each
// wrapper does one thing, and callers choose the stack and its order.
package decorator

import "sync"

// Store is the interface being decorated.
type Store interface {
	Get(key string) (string, error)
}

// StoreFunc lets a function be a Store.
type StoreFunc func(string) (string, error)

// Get implements Store.
func (f StoreFunc) Get(k string) (string, error) { return f(k) }

// Wrapper turns one Store into another.
type Wrapper func(Store) Store

// Wrap applies wrappers so that the first one listed is the outermost.
func Wrap(s Store, ws ...Wrapper) Store {
	for i := len(ws) - 1; i >= 0; i-- {
		s = ws[i](s)
	}
	return s
}

// Retry makes up to n attempts (at least one) and returns the last error.
func Retry(n int) Wrapper {
	return func(next Store) Store {
		return StoreFunc(func(k string) (v string, err error) {
			for i := 0; i == 0 || i < n; i++ {
				if v, err = next.Get(k); err == nil {
					return v, nil
				}
			}
			return "", err
		})
	}
}

// Cache remembers successful reads forever. Errors are not cached.
func Cache() Wrapper {
	return func(next Store) Store {
		var mu sync.Mutex
		seen := map[string]string{}
		return StoreFunc(func(k string) (string, error) {
			mu.Lock()
			v, ok := seen[k]
			mu.Unlock()
			if ok {
				return v, nil
			}
			v, err := next.Get(k)
			if err == nil {
				mu.Lock()
				seen[k] = v
				mu.Unlock()
			}
			return v, err
		})
	}
}

// Log reports every call that reaches it.
func Log(printf func(format string, args ...any)) Wrapper {
	return func(next Store) Store {
		return StoreFunc(func(k string) (string, error) {
			v, err := next.Get(k)
			printf("get %s -> %q %v\n", k, v, err)
			return v, err
		})
	}
}
