// Command example builds a small tree, prints it like du, and moves things.
package main

import (
	"fmt"
	"log"

	mfs "github.com/neerajsinghi/low-level-design-go/problems/in-memory-filesystem"
)

func main() {
	fs := mfs.New()
	check(fs.Mkdir("/docs"))
	check(fs.Mkdir("/docs/drafts"))
	check(fs.Write("/docs/readme.md", []byte("hello world")))
	check(fs.Write("/docs/drafts/post.md", []byte("todo")))
	du(fs)
	fmt.Println("mv /docs /docs/drafts/old:", fs.Move("/docs", "/docs/drafts/old"))
	check(fs.Move("/docs/drafts", "/archive"))
	fmt.Println("rm /archive:", fs.Remove("/archive", false))
	du(fs)
}

func du(fs *mfs.FS) {
	check(fs.Walk("/", func(path string, size int) { fmt.Printf("%4d  %s\n", size, path) }))
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
