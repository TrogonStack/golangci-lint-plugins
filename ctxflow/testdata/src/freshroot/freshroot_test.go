package freshroot

import (
	"context"
	"testing"
)

func TestMain(t *testing.T) {
	_ = context.Background() // want `context.Background`
	_ = t.Context()
}
