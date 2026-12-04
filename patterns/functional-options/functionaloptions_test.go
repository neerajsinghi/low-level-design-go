package functionaloptions

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestErrorsAreJoined(t *testing.T) {
	c, err := New("", WithTimeout(0), WithRetries(-1))
	if c != nil || err == nil {
		t.Fatalf("got %v, %v", c, err)
	}
	for _, want := range []string{"address", "timeout", "retries"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %s: %v", want, err)
		}
	}
}

func Example() {
	plain, _ := New("db:5432")
	tuned, _ := New("db:5432", WithTimeout(time.Second), WithRetries(0))
	fmt.Println(plain.timeout, plain.retries)
	fmt.Println(tuned.timeout, tuned.retries)
	// Output:
	// 5s 2
	// 1s 0
}
