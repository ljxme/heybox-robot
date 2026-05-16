package logger

import (
	"io"
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var L *zap.Logger

func Init(logDir string) {
	consoleCfg := zap.NewProductionEncoderConfig()
	consoleCfg.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	consoleCfg.EncodeLevel = zapcore.CapitalColorLevelEncoder
	consoleEncoder := zapcore.NewConsoleEncoder(consoleCfg)

	// Ensure log directory exists
	if err := os.MkdirAll(logDir, 0755); err != nil {
		panic(err)
	}

	logFile := logDir + "/" + time.Now().Format("2006-01-02_15-04-05") + ".log"
	file, err := os.Create(logFile)
	if err != nil {
		panic(err)
	}

	fileCfg := zap.NewProductionEncoderConfig()
	fileCfg.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	fileEncoder := zapcore.NewConsoleEncoder(fileCfg)

	core := zapcore.NewTee(
		zapcore.NewCore(consoleEncoder, zapcore.AddSync(os.Stdout), zap.InfoLevel),
		zapcore.NewCore(fileEncoder, zapcore.AddSync(file), zap.InfoLevel),
	)

	L = zap.New(core, zap.AddCaller(), zap.AddStacktrace(zap.ErrorLevel))
	L.Info("[LOGGER] initialized", zap.String("file", logFile))
}

// Sync flushes any buffered log entries.
func Sync() {
	if L != nil {
		_ = L.Sync()
	}
}

// Fatalf logs a fatal message with an error and exits.
func Fatalf(msg string, err error) {
	if L != nil {
		L.Fatal(msg, zap.Error(err))
	} else {
		panic(err)
	}
}

// Nop creates a no-op logger for testing.
func Nop() {
	L = zap.NewNop()
}

// NewForTest returns a logger that writes to the given writer (for tests).
func NewForTest(w io.Writer) *zap.Logger {
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.EncodeTime = zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05")
	core := zapcore.NewCore(
		zapcore.NewConsoleEncoder(encCfg),
		zapcore.AddSync(w),
		zap.DebugLevel,
	)
	return zap.New(core)
}
