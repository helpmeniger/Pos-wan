// Package logx provides centralized logging: daily JSON log files in logs/ plus
// important events mirrored in the SQLite "events" table.
package logx

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

// EventSink stores events in the database.
type EventSink interface {
	AddEvent(ctx context.Context, level, source, msg, data string) error
}

// Logger is the application logger.
type Logger struct {
	dir  string
	mu   sync.Mutex
	day  string
	f    *os.File
	sink EventSink
	echo io.Writer
}

// New creates a logger writing into dir.
func New(dir string, echo io.Writer) (*Logger, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	return &Logger{dir: dir, echo: echo}, nil
}

// SetSink attaches the database sink.
func (l *Logger) SetSink(s EventSink) {
	l.mu.Lock()
	l.sink = s
	l.mu.Unlock()
}

// Dir returns the log directory.
func (l *Logger) Dir() string { return l.dir }

func (l *Logger) writer() io.Writer {
	day := time.Now().Format("2006-01-02")
	if l.f == nil || l.day != day {
		if l.f != nil {
			l.f.Close()
		}
		f, err := os.OpenFile(filepath.Join(l.dir, "marwa-"+day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o640)
		if err != nil {
			return io.Discard
		}
		l.f, l.day = f, day
	}
	return l.f
}

// Log writes an entry. Levels: debug, info, warn, error, critical.
// Entries of level info and above are also stored in the database.
func (l *Logger) Log(level, source, msg string, kv ...any) {
	rec := map[string]any{"ts": time.Now().Format(time.RFC3339), "level": level, "source": source, "msg": msg}
	data := map[string]any{}
	for i := 0; i+1 < len(kv); i += 2 {
		k := fmt.Sprint(kv[i])
		v := kv[i+1]
		if e, ok := v.(error); ok {
			v = e.Error()
		}
		data[k] = v
		rec[k] = v
	}
	line, _ := json.Marshal(rec)
	l.mu.Lock()
	w := l.writer()
	w.Write(append(line, '\n'))
	if l.echo != nil {
		fmt.Fprintf(l.echo, "%s [%s] %s: %s\n", time.Now().Format("15:04:05"), strings.ToUpper(level), source, msg)
	}
	sink := l.sink
	l.mu.Unlock()
	if sink != nil && level != "debug" {
		d := ""
		if len(data) > 0 {
			b, _ := json.Marshal(data)
			d = string(b)
		}
		sink.AddEvent(context.Background(), level, source, msg, d)
	}
}

// Debug logs at debug level.
func (l *Logger) Debug(source, msg string, kv ...any) { l.Log("debug", source, msg, kv...) }

// Info logs at info level.
func (l *Logger) Info(source, msg string, kv ...any) { l.Log("info", source, msg, kv...) }

// Warn logs at warning level.
func (l *Logger) Warn(source, msg string, kv ...any) { l.Log("warn", source, msg, kv...) }

// Error logs at error level.
func (l *Logger) Error(source, msg string, kv ...any) { l.Log("error", source, msg, kv...) }

// Critical logs at critical level.
func (l *Logger) Critical(source, msg string, kv ...any) { l.Log("critical", source, msg, kv...) }

// Slog returns a slog.Logger writing debug entries through this logger (for libraries).
func (l *Logger) Slog(source string) *slog.Logger {
	return slog.New(slog.NewTextHandler(writerFunc(func(p []byte) (int, error) {
		l.Debug(source, strings.TrimSpace(string(p)))
		return len(p), nil
	}), nil))
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

// Files lists log files (newest first).
func (l *Logger) Files() ([]string, error) {
	m, err := filepath.Glob(filepath.Join(l.dir, "*.log"))
	sort.Sort(sort.Reverse(sort.StringSlice(m)))
	return m, err
}

// Prune deletes log files older than days.
func (l *Logger) Prune(days int) {
	files, _ := l.Files()
	limit := time.Now().AddDate(0, 0, -days)
	for _, f := range files {
		if st, err := os.Stat(f); err == nil && st.ModTime().Before(limit) {
			os.Remove(f)
		}
	}
}

// Close closes the current file.
func (l *Logger) Close() {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.f != nil {
		l.f.Close()
		l.f = nil
	}
}

// Nop returns a logger that writes nowhere (tests).
func Nop() *Logger { return &Logger{dir: os.TempDir(), f: nopFile()} }

func nopFile() *os.File {
	f, _ := os.Open(os.DevNull)
	return f
}
