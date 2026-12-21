package logx

import (
	"context"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Logger writes structured logs to stdout and to daily files under logs/.
type Logger struct {
	*slog.Logger
	swaggerPath string
	files       *dailyFiles
}

// New opens the daily log files and mirrors them to stdout.
// A file that cannot be created does not stop the process; stdout still receives the lines.
func New(env, swaggerPath string) *Logger {
	level := slog.LevelWarn
	if env == "development" || env == "test" {
		level = slog.LevelDebug
	}
	files := openDaily()
	writer := io.MultiWriter(os.Stdout, files)
	return &Logger{
		Logger:      slog.New(slog.NewJSONHandler(writer, &slog.HandlerOptions{Level: level})),
		swaggerPath: swaggerPath,
		files:       files,
	}
}

// Discard logs nothing. Tests use it so they do not create log files.
func Discard() *Logger {
	return &Logger{Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
}

// Unnatural writes the error to the main log and, when it is not routine noise,
// also to the daily unnatural-errors file.
func (l *Logger) Unnatural(msg string, attrs ...any) {
	if l == nil || l.Logger == nil {
		return
	}
	l.Error(msg, attrs...)
	if l.files == nil {
		return
	}
	l.files.mu.Lock()
	defer l.files.mu.Unlock()
	l.files.rotate(time.Now())
	if l.files.unnatural == nil {
		return
	}
	record := slog.NewRecord(time.Now(), slog.LevelError, msg, 0)
	record.Add(attrs...)
	_ = slog.NewJSONHandler(l.files.unnatural, nil).Handle(context.Background(), record)
}

// Close releases the log files.
func (l *Logger) Close() {
	if l != nil && l.files != nil {
		l.files.Close()
	}
}

type dailyFiles struct {
	mu        sync.Mutex
	dir       string
	day       string
	app       *os.File
	unnatural *os.File
}

func openDaily() *dailyFiles {
	d := &dailyFiles{dir: "logs"}
	if err := os.MkdirAll(d.dir, 0o755); err != nil {
		return &dailyFiles{dir: d.dir}
	}
	d.rotate(time.Now())
	return d
}

func (d *dailyFiles) Write(p []byte) (int, error) {
	if d == nil {
		return len(p), nil
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.rotate(time.Now())
	if d.app == nil {
		return len(p), nil
	}
	return d.app.Write(p)
}

func (d *dailyFiles) rotate(now time.Time) {
	day := now.Format("2006-01-02")
	if day == d.day && d.app != nil {
		return
	}
	if d.app != nil {
		_ = d.app.Close()
	}
	if d.unnatural != nil {
		_ = d.unnatural.Close()
	}
	app, err := os.OpenFile(filepath.Join(d.dir, "app-"+day+".log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		d.app = nil
		d.unnatural = nil
		return
	}
	unnatural, err := os.OpenFile(filepath.Join(d.dir, "app-"+day+".unnatural-errors.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		_ = app.Close()
		d.app = nil
		d.unnatural = nil
		return
	}
	d.day = day
	d.app = app
	d.unnatural = unnatural
}

func (d *dailyFiles) Close() {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.app != nil {
		_ = d.app.Close()
	}
	if d.unnatural != nil {
		_ = d.unnatural.Close()
	}
}
