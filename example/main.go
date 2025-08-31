package main

import (
	"log/slog"
	"os"

	"github.com/flaticols/tuilog"
)

func main() {
	h := tuilog.New(os.Stderr)

	l := slog.New(h)
	slog.SetDefault(l)

	slog.Info("hello world")
	slog.Warn("hello world")
	slog.Debug("hello world")
	slog.Error("hello world")
	slog.Info("hello world", slog.String("foo", "bar"))
	slog.Warn("hello world", slog.String("foo", "bar"))
	slog.Error("hello world", slog.String("foo", "bar"))

	gitlog := l.WithGroup("git")
	gitlog.Info("hello world")

	iolog := l.WithGroup("io")
	iolog.Info("hello world")
}
