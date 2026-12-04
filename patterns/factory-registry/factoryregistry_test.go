package factoryregistry

import (
	"fmt"
	"testing"
)

type notifier interface{ Notify(msg string) string }

type email struct{ to string }
type sms struct{ number string }

func (e email) Notify(m string) string { return "email to " + e.to + ": " + m }
func (s sms) Notify(m string) string   { return "sms to " + s.number + ": " + m }

func registry(t interface{ Fatal(...any) }) *Registry[notifier] {
	r := &Registry[notifier]{}
	if err := r.Register("email", func(a string) (notifier, error) { return email{a}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := r.Register("sms", func(a string) (notifier, error) { return sms{a}, nil }); err != nil {
		t.Fatal(err)
	}
	return r
}

func TestDuplicateAndNil(t *testing.T) {
	r := registry(t)
	if r.Register("sms", func(string) (notifier, error) { return nil, nil }) == nil {
		t.Error("duplicate accepted")
	}
	if r.Register("push", nil) == nil {
		t.Error("nil constructor accepted")
	}
}

func Example() {
	r := registry(&testing.T{})
	for _, spec := range []string{"email:ops@example.com", "sms:555-0100", "pager:1"} {
		n, err := r.New(spec)
		if err != nil {
			fmt.Println(err)
			continue
		}
		fmt.Println(n.Notify("disk full"))
	}
	// Output:
	// email to ops@example.com: disk full
	// sms to 555-0100: disk full
	// factoryregistry: unknown "pager", have [email sms]
}
