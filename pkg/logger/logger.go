package logger

import (
	"go.uber.org/zap"
)

// Init initializes the global logger and returns a cleanup function
func Init() (func(), error) {
	l, err := zap.NewProduction()
	if err != nil {
		return nil, err
	}

	undo := zap.ReplaceGlobals(l)

	cleanup := func() {
		_ = l.Sync()
		undo()
	}

	return cleanup, nil
}
