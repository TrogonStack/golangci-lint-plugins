package slogcalls

import "log/slog"

func saved(logger *slog.Logger, other func(string, ...any)) {
	warn := logger.Warn
	warn("slow") // want "Warn drops the context; call WarnContext"
	alias := warn
	defer alias("done") // want "Warn drops the context"
	var info = slog.Info
	go info("ready") // want "Info drops the context"
	expression := (*slog.Logger).Error
	expression(logger, "error") // want "Error drops the context"
	unused := logger.Warn
	_ = unused
	changed := logger.Warn
	changed = other
	changed("safe")
	escaped := logger.Warn
	*(&escaped) = other
	escaped("safe")
	{
		warn := other
		warn("safe")
	}
}
