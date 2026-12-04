// Package inmemoryfilesystem is a small hierarchical file system. Files and
// directories share one node interface (the Composite pattern), so size and
// traversal don't need to know which they are looking at.
package inmemoryfilesystem

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
)

var (
	ErrNotFound = errors.New("no such file or directory")
	ErrExists   = errors.New("already exists")
	ErrNotDir   = errors.New("not a directory")
	ErrIsDir    = errors.New("is a directory")
	ErrNotEmpty = errors.New("directory not empty")
	ErrInvalid  = errors.New("invalid path or move")
)

type node interface {
	size() int
	walk(path string, fn func(path string, size int))
}

type file struct{ data []byte }

func (f *file) size() int                              { return len(f.data) }
func (f *file) walk(path string, fn func(string, int)) { fn(path, f.size()) }

type dir struct{ children map[string]node }

func newDir() *dir { return &dir{children: map[string]node{}} }

func (d *dir) size() int {
	n := 0
	for _, c := range d.children {
		n += c.size()
	}
	return n
}

func (d *dir) walk(path string, fn func(string, int)) {
	fn(path, d.size())
	for _, name := range d.names() {
		d.children[name].walk(strings.TrimSuffix(path, "/")+"/"+name, fn)
	}
}

func (d *dir) names() []string {
	out := make([]string, 0, len(d.children))
	for n := range d.children {
		out = append(out, n)
	}
	sort.Strings(out)
	return out
}

// FS is safe for concurrent use.
type FS struct {
	mu   sync.RWMutex
	root *dir
}

// New returns a file system holding only "/".
func New() *FS { return &FS{root: newDir()} }

// split turns an absolute path into its parts. "." and ".." are rejected
// rather than resolved, which keeps every path unambiguous.
func split(path string) ([]string, error) {
	if !strings.HasPrefix(path, "/") {
		return nil, fmt.Errorf("%w: %q is not absolute", ErrInvalid, path)
	}
	var parts []string
	for _, p := range strings.Split(path, "/") {
		if p == "." || p == ".." {
			return nil, fmt.Errorf("%w: %q", ErrInvalid, path)
		}
		if p != "" {
			parts = append(parts, p)
		}
	}
	return parts, nil
}

func (fs *FS) lookup(parts []string) (node, error) {
	var n node = fs.root
	for _, p := range parts {
		d, ok := n.(*dir)
		if !ok {
			return nil, ErrNotDir
		}
		if n, ok = d.children[p]; !ok {
			return nil, fmt.Errorf("%w: %s", ErrNotFound, p)
		}
	}
	return n, nil
}

// parent returns the directory that holds path, and path's last element.
func (fs *FS) parent(path string) (*dir, string, error) {
	parts, err := split(path)
	if err != nil {
		return nil, "", err
	}
	if len(parts) == 0 {
		return nil, "", fmt.Errorf("%w: cannot change the root", ErrInvalid)
	}
	n, err := fs.lookup(parts[:len(parts)-1])
	if err != nil {
		return nil, "", err
	}
	d, ok := n.(*dir)
	if !ok {
		return nil, "", ErrNotDir
	}
	return d, parts[len(parts)-1], nil
}

// Mkdir creates one directory. Its parent must exist.
func (fs *FS) Mkdir(path string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	d, name, err := fs.parent(path)
	if err != nil {
		return err
	}
	if _, ok := d.children[name]; ok {
		return fmt.Errorf("%w: %s", ErrExists, path)
	}
	d.children[name] = newDir()
	return nil
}

// Write creates or replaces a file.
func (fs *FS) Write(path string, data []byte) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	d, name, err := fs.parent(path)
	if err != nil {
		return err
	}
	if _, ok := d.children[name].(*dir); ok {
		return fmt.Errorf("%w: %s", ErrIsDir, path)
	}
	d.children[name] = &file{append([]byte(nil), data...)}
	return nil
}

// Read returns a copy of a file's contents.
func (fs *FS) Read(path string) ([]byte, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	n, err := fs.get(path)
	if err != nil {
		return nil, err
	}
	f, ok := n.(*file)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrIsDir, path)
	}
	return append([]byte(nil), f.data...), nil
}

// List returns a directory's entries in name order.
func (fs *FS) List(path string) ([]string, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	n, err := fs.get(path)
	if err != nil {
		return nil, err
	}
	d, ok := n.(*dir)
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrNotDir, path)
	}
	return d.names(), nil
}

// Remove deletes a file, or a directory. A directory with anything in it
// needs recursive.
func (fs *FS) Remove(path string, recursive bool) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	d, name, err := fs.parent(path)
	if err != nil {
		return err
	}
	n, ok := d.children[name]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, path)
	}
	if sub, ok := n.(*dir); ok && len(sub.children) > 0 && !recursive {
		return fmt.Errorf("%w: %s", ErrNotEmpty, path)
	}
	delete(d.children, name)
	return nil
}

// Move renames a file or directory. It never overwrites, and refuses to move
// a directory into itself, which would detach it from the root for good.
func (fs *FS) Move(from, to string) error {
	fs.mu.Lock()
	defer fs.mu.Unlock()
	src, srcName, err := fs.parent(from)
	if err != nil {
		return err
	}
	n, ok := src.children[srcName]
	if !ok {
		return fmt.Errorf("%w: %s", ErrNotFound, from)
	}
	a, _ := split(from) // parent already validated it
	b, err := split(to)
	if err != nil {
		return err
	}
	if len(b) >= len(a) && strings.Join(a, "/") == strings.Join(b[:len(a)], "/") {
		return fmt.Errorf("%w: cannot move %s inside itself", ErrInvalid, from)
	}
	dst, dstName, err := fs.parent(to)
	if err != nil {
		return err
	}
	if _, ok := dst.children[dstName]; ok {
		return fmt.Errorf("%w: %s", ErrExists, to)
	}
	dst.children[dstName] = n
	delete(src.children, srcName)
	return nil
}

// Size is the total bytes in a file or everything under a directory.
func (fs *FS) Size(path string) (int, error) {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	n, err := fs.get(path)
	if err != nil {
		return 0, err
	}
	return n.size(), nil
}

// Walk visits path and everything under it, parents before children. fn must
// not call back into the file system.
func (fs *FS) Walk(path string, fn func(path string, size int)) error {
	fs.mu.RLock()
	defer fs.mu.RUnlock()
	parts, err := split(path)
	if err != nil {
		return err
	}
	n, err := fs.lookup(parts)
	if err != nil {
		return err
	}
	n.walk("/"+strings.Join(parts, "/"), fn)
	return nil
}

func (fs *FS) get(path string) (node, error) {
	parts, err := split(path)
	if err != nil {
		return nil, err
	}
	return fs.lookup(parts)
}
