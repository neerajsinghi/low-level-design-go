// Package factoryregistry creates implementations by name, so callers can
// pick one from configuration without importing or switching over them all.
package factoryregistry

import (
	"fmt"
	"sort"
	"strings"
	"sync"
)

// Registry maps names to constructors of T. Its zero value is ready to use.
type Registry[T any] struct {
	mu sync.RWMutex
	m  map[string]func(arg string) (T, error)
}

// Register adds a constructor. A duplicate name is an error rather than a
// silent replacement, because which one won would depend on start-up order.
func (r *Registry[T]) Register(name string, build func(arg string) (T, error)) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.m[name]; ok || build == nil {
		return fmt.Errorf("factoryregistry: %q is already registered or nil", name)
	}
	if r.m == nil {
		r.m = map[string]func(string) (T, error){}
	}
	r.m[name] = build
	return nil
}

// New builds from a "name:arg" spec. The error for an unknown name lists the
// known ones, which is what someone fixing a config file needs.
func (r *Registry[T]) New(spec string) (T, error) {
	name, arg, _ := strings.Cut(spec, ":")
	r.mu.RLock()
	build, ok := r.m[name]
	names := make([]string, 0, len(r.m))
	for n := range r.m {
		names = append(names, n)
	}
	r.mu.RUnlock()
	if !ok {
		var zero T
		sort.Strings(names)
		return zero, fmt.Errorf("factoryregistry: unknown %q, have %v", name, names)
	}
	return build(arg) // outside the lock, so a constructor may use the registry
}
