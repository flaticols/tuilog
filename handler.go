package tuilog

import (
	"context"
	"io"
	"log"
	"log/slog"
	"strings"

	"github.com/fatih/color"
)

const symbol = "•"

type Handler struct {
	slog.Handler
	l     *log.Logger
	group string
}

func New(out io.Writer) slog.Handler {
	return Handler{l: log.New(out, "", 0)}
}

func (h Handler) Enabled(ctx context.Context, level slog.Level) bool {
	return true
}

func (h Handler) Handle(ctx context.Context, record slog.Record) error {
	l := record.Level.String()

	switch record.Level {
	case slog.LevelDebug:
		l = color.BlueString(symbol)
	case slog.LevelInfo:
		l = color.WhiteString(symbol)
	case slog.LevelWarn:
		l = color.YellowString(symbol)
	case slog.LevelError:
		l = color.RedString(symbol)
	}

	if h.group != "" {
		l = l + " " + color.HiCyanString(h.group)
	}

	msg := record.Message

	if record.NumAttrs() > 0 {
		fields := make(map[string]slog.Value, record.NumAttrs())
		record.Attrs(func(attr slog.Attr) bool {
			fields[attr.Key] = attr.Value
			return true
		})

		h.l.Println(l, msg, h.prettyAttrs(fields))
	} else {
		h.l.Println(l, msg)
	}

	return nil
}

func (h Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	//TODO implement me
	panic("implement me")
}

func (h Handler) WithGroup(name string) slog.Handler {
	h.group = name
	return h
}

func (h Handler) prettyAttrs(attrs map[string]slog.Value) string {
	sb := strings.Builder{}
	sb.WriteString("\n\r")

	for k, v := range attrs {
		sb.WriteString("\t")
		sb.WriteString(color.WhiteString(k))
		sb.WriteString(": ")
		sb.WriteString(v.String())
		sb.WriteString("\r")
	}

	return sb.String()
}
