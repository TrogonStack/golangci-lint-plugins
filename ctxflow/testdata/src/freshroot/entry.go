package freshroot

import . "context"

func init() {
	for range 2 {
		_ = Background() // want "context.Background"
	}
	for i := 0; i < 1; i++ {
		_ = Background() // want "context.Background"
	}
	_ = TODO() // want "context.TODO"
	_ = (Background)()
	_ = Background() // want "context.Background"
}

type other struct{}

func (other) Background() {}
func (other) TODO()       {}

func init() {
	context := other{}
	context.TODO()
	context.Background()
	_ = Background()
}
