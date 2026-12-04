package inmemoryfilesystem

import (
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
)

// tree builds /a/b/, /a/f (5 bytes) and /a/b/g (3 bytes).
func tree(t *testing.T) *FS {
	t.Helper()
	fs := New()
	for _, err := range []error{
		fs.Mkdir("/a"), fs.Mkdir("/a/b"),
		fs.Write("/a/f", []byte("hello")), fs.Write("/a/b/g", []byte("abc")),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	return fs
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		do   func(fs *FS) error
		want error
	}{
		{"mkdir without parent", func(fs *FS) error { return fs.Mkdir("/x/y") }, ErrNotFound},
		{"mkdir twice", func(fs *FS) error { return fs.Mkdir("/a") }, ErrExists},
		{"mkdir root", func(fs *FS) error { return fs.Mkdir("/") }, ErrInvalid},
		{"relative path", func(fs *FS) error { return fs.Mkdir("x") }, ErrInvalid},
		{"dot dot", func(fs *FS) error { return fs.Mkdir("/a/../x") }, ErrInvalid},
		{"path through a file", func(fs *FS) error { return fs.Mkdir("/a/f/x") }, ErrNotDir},
		{"write over a directory", func(fs *FS) error { return fs.Write("/a/b", nil) }, ErrIsDir},
		{"read a directory", func(fs *FS) error { _, err := fs.Read("/a"); return err }, ErrIsDir},
		{"list a file", func(fs *FS) error { _, err := fs.List("/a/f"); return err }, ErrNotDir},
		{"remove non-empty", func(fs *FS) error { return fs.Remove("/a", false) }, ErrNotEmpty},
		{"remove missing", func(fs *FS) error { return fs.Remove("/z", true) }, ErrNotFound},
		{"move into itself", func(fs *FS) error { return fs.Move("/a", "/a/b/c") }, ErrInvalid},
		{"move onto existing", func(fs *FS) error { return fs.Move("/a/f", "/a/b") }, ErrExists},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fs := tree(t)
			if err := tt.do(fs); !errors.Is(err, tt.want) {
				t.Errorf("err = %v, want %v", err, tt.want)
			}
			if n, _ := fs.Size("/"); n != 8 {
				t.Errorf("failed call changed the tree: size %d", n)
			}
		})
	}
}

func TestReadReturnsACopy(t *testing.T) {
	fs := tree(t)
	b, _ := fs.Read("/a/f")
	b[0] = 'X'
	if b, _ = fs.Read("/a/f"); string(b) != "hello" {
		t.Errorf("contents = %q", b)
	}
}

func TestMoveKeepsSubtree(t *testing.T) {
	fs := tree(t)
	if err := fs.Move("/a/b", "/ab"); err != nil { // /ab only shares a prefix with /a
		t.Fatal(err)
	}
	if b, err := fs.Read("/ab/g"); err != nil || string(b) != "abc" {
		t.Errorf("%q, %v", b, err)
	}
	if names, _ := fs.List("/a"); !reflect.DeepEqual(names, []string{"f"}) {
		t.Errorf("/a = %v", names)
	}
	if err := fs.Move("/a", "/abc"); err != nil {
		t.Errorf("sibling with a shared prefix: %v", err)
	}
}

func TestWalk(t *testing.T) {
	var got []string
	if err := tree(t).Walk("/", func(p string, n int) { got = append(got, fmt.Sprint(p, " ", n)) }); err != nil {
		t.Fatal(err)
	}
	want := []string{"/ 8", "/a 8", "/a/b 3", "/a/b/g 3", "/a/f 5"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestConcurrentUse(t *testing.T) {
	fs := New()
	var wg sync.WaitGroup
	for i := range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := fs.Write(fmt.Sprintf("/f%d", i), []byte("x")); err != nil {
				t.Error(err)
			}
			_, _ = fs.List("/")
		}()
	}
	wg.Wait()
	if n, _ := fs.Size("/"); n != 50 {
		t.Errorf("size = %d", n)
	}
}
