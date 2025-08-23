package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"

	"github.com/sadpenguinn/breaking/internal/app/breaking/di"
)

func main() {
	ctx := context.Background()

	lifecycle, err := di.Resolve(ctx)
	if err != nil {
		slog.Error("di.Resolve:", err)
		return
	}

	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt)

	err = lifecycle.Starter(ctx)
	if err != nil {
		slog.Error("lifecycle.Starter:", err)
		return
	}

	select {
	case <-c:
		// Waiting stop command
	}

	err = lifecycle.Stopper(ctx)
	if err != nil {
		slog.Error("lifecycle.Stopper:", err)
		return
	}
}
