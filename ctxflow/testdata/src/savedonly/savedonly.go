package savedonly

import (
	"context"
	"log/slog"
	"os/exec"
)

func run(parent context.Context) {
	slog.Info("direct")
	info := slog.Info
	info("saved") // want "Info drops the context.*available: parent"
	command := exec.Command
	_ = command("echo")
	_ = context.Background() // want "context.Background"
	_ = context.TODO()
	slog.InfoContext(nil, "literal")
	var empty context.Context
	slog.InfoContext(empty, "local") // want "nil context.*available: parent"
}
