package testfile

import (
	"context"
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	_ = context.TODO() // want `context.TODO`
	_ = context.Background()
	_ = context.Background() // want `context.Background`
	_ = context.Background   // want `context.Background`
	os.Exit(m.Run())
}

func TestSomething(t *testing.T) {
	_ = context.Background() // want `context.Background starts a new context`
	_ = context.TODO()       // want `context.TODO`
	_ = t.Context()
}

func ExampleSomething() {
	_ = context.TODO()     // want `context.TODO`
	_ = context.Background // want `context.Background`
	_ = context.Background()
	_ = context.Background() // want `context.Background`
}

func Example() {
	func() {
		_ = context.Background() // want `context.Background`
	}()
	_ = context.Background()
}

func Examplehelper() {
	_ = context.Background() // want `context.Background`
}
