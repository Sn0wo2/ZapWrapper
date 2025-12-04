package zaplog

import (
	"os"
	"path/filepath"
	"time"

	"github.com/Sn0wo2/go-common/helper"
	"github.com/mattn/go-colorable"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
)

func New(opts ...Option) (*Logger, error) {
	o := newOptions()
	for _, opt := range opts {
		opt(o)
	}

	var level zapcore.Level
	if err := level.UnmarshalText(helper.StringToBytes(o.Level)); err != nil {
		level = zapcore.DebugLevel
	}

	cores := []zapcore.Core{
		zapcore.NewCore(
			zapcore.NewConsoleEncoder(ConsoleEncoder),
			zapcore.AddSync(colorable.NewColorableStdout()),
			level,
		),
	}

	if o.EnableFile {
		if o.Dir == "" {
			return nil, os.ErrNotExist
		}

		logDir, err := filepath.Abs(o.Dir)
		if err != nil {
			return nil, err
		}

		if err := os.MkdirAll(logDir, 0o750); err != nil {
			return nil, err
		}

		cores = append(cores, zapcore.NewCore(
			zapcore.NewConsoleEncoder(FileEncoder),
			zapcore.AddSync(&lumberjack.Logger{
				Filename:   filepath.Join(logDir, time.Now().Format(o.FileFormat)),
				MaxSize:    10,
				MaxBackups: 5,
				MaxAge:     30,
				Compress:   true,
				LocalTime:  true,
			}),
			level,
		))
	}

	return &Logger{
		zap.New(zapcore.NewTee(cores...),
			zap.AddCaller(),
			zap.AddStacktrace(zapcore.ErrorLevel),
		),
	}, nil
}
