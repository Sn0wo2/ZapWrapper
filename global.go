package zaplog

import "go.uber.org/zap"

func (l *Logger) ReplaceGlobals() {
	zap.ReplaceGlobals(l.Logger)
}
