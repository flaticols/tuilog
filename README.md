# tuilog

A colorful terminal-friendly slog.Handler for Go TUI and CLI tools.

## Features

- Colored symbols for different log levels
- Group-based logging with colored names
- Pretty-printed structured attributes
- Standard `log/slog` interface

## Usage

```go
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
    slog.Warn("connection timeout", slog.String("host", "api.example.com"))
    
    gitlog := l.WithGroup("git")
    gitlog.Info("repository cloned")
}
```

## Installation

```bash
go get github.com/flaticols/tuilog
```

## Example Output

```
• hello world
• hello world
• hello world
• hello world
• hello world
        foo: bar
• hello world
        foo: bar
• hello world
        foo: bar
• git hello world
• io hello world
```

## Log Levels

- **Debug**: Blue • symbol
- **Info**: White • symbol  
- **Warn**: Yellow • symbol
- **Error**: Red • symbol