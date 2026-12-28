package logonly

import (
	"context"
	"log/slog"
	"os/exec"
)

func run(parent context.Context) {
	slog.Info("direct") // want "Info drops the context.*ctx instead$"
	info := slog.Info
	info("saved")
	_ = exec.Command("echo")
	_ = context.Background()
	_ = context.TODO()               // want "context.TODO"
	slog.InfoContext(nil, "literal") // want "nil context.*in a test$"
	var empty context.Context
	slog.InfoContext(empty, "local")
}
