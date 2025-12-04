package zaplog

import "go.uber.org/zap"

type Logger struct {
	*zap.Logger
}
