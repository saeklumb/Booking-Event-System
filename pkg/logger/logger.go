package logger

import (
	"log"

	"go.uber.org/zap"
)

var Log *zap.Logger

func Init() {
	var err error
	Log, err = zap.NewProduction()
	if err != nil {
		log.Fatalf("init logger: %v", err)
	}
}
