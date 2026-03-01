package pkg

import (
	"github.com/sirupsen/logrus"
	"os"
)

type Logger struct {
	entry *logrus.Entry
}

var log *logrus.Logger

func InitLog() {
	log = logrus.New()
	log.SetOutput(os.Stdout)
	log.SetLevel(logrus.DebugLevel)
	log.SetFormatter(&logrus.TextFormatter{})
}
