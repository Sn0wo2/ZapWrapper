package zaplog

import (
	"strings"
	"time"

	"go.uber.org/zap/zapcore"
)

var ConsoleEncoder = NewConsoleEncoderConfig()
var FileEncoder = NewFileEncoderConfig()

func NewConsoleEncoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:          "time",
		LevelKey:         "level",
		NameKey:          "logger",
		CallerKey:        "caller",
		MessageKey:       "msg",
		StacktraceKey:    "stacktrace",
		LineEnding:       zapcore.DefaultLineEnding,
		ConsoleSeparator: " ",
		EncodeTime: func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(White + t.Format("15:04:05") + Reset)
		},
		EncodeLevel: func(l zapcore.Level, enc zapcore.PrimitiveArrayEncoder) {
			label := l.CapitalString()
			if color, ok := map[zapcore.Level]string{
				zapcore.DebugLevel:  Magenta,
				zapcore.InfoLevel:   Green,
				zapcore.WarnLevel:   Yellow + Bold,
				zapcore.ErrorLevel:  Red + Bold,
				zapcore.DPanicLevel: Cyan + Bold,
				zapcore.PanicLevel:  BoldWhiteBg + Red,
				zapcore.FatalLevel:  BoldRedBg + White,
			}[l]; ok {
				enc.AppendString(color + "[" + label + "]" + Reset)
			} else {
				enc.AppendString("[" + label + "]")
			}
		},
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller: func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(Cyan + strings.TrimPrefix(caller.TrimmedPath(), "ClashRuleGenerator/") + Reset)
		},
	}
}

func NewFileEncoderConfig() zapcore.EncoderConfig {
	return zapcore.EncoderConfig{
		TimeKey:        "time",
		LevelKey:       "level",
		NameKey:        "logger",
		CallerKey:      "caller",
		MessageKey:     "msg",
		StacktraceKey:  "stacktrace",
		LineEnding:     zapcore.DefaultLineEnding,
		EncodeTime:     zapcore.TimeEncoderOfLayout("2006-01-02 15:04:05"),
		EncodeLevel:    zapcore.CapitalLevelEncoder,
		EncodeDuration: zapcore.SecondsDurationEncoder,
		EncodeCaller: func(caller zapcore.EntryCaller, enc zapcore.PrimitiveArrayEncoder) {
			enc.AppendString(Cyan + strings.TrimPrefix(caller.TrimmedPath(), "ClashRuleGenerator/") + Reset)
		},
	}
}
