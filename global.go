package zaplog

import "go.uber.org/zap"

func Get(component string) *zap.Logger {
	return zap.L().Named(component)
}

func (l *Logger) ReplaceGlobals() {
	zap.ReplaceGlobals(l.Logger)
}
