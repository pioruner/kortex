package logme

import (
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/sirupsen/logrus"
)

type LogMe struct {
	lme *logrus.Logger
}

func New(logDir, name string) *LogMe {
	// создаём папку logs, если нет
	if err := os.MkdirAll(filepath.Join(logDir, "logs"), 0755); err != nil {
		logrus.WithError(err).Error("Ошибка при создании каталога logs")
	}

	logFile := filepath.Join(filepath.Join(logDir, "logs"), name+"_"+time.Now().Format("2006-01-02")+".log")
	file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		logrus.WithError(err).Error("Не удалось открыть лог-файл, используется только stdout")
	}

	mw := io.MultiWriter(os.Stdout, file)
	lme := logrus.New()
	lme.SetOutput(mw)
	lme.SetFormatter(&logrus.TextFormatter{
		FullTimestamp:   true,
		TimestampFormat: "15:04:05",
	})
	lme.SetLevel(logrus.InfoLevel)
	return &LogMe{lme: lme}
}

func (l *LogMe) I(info, name string, field ...interface{}) {
	l.lme.WithField(name, field).Info(info)
}

func (l *LogMe) E(info string, err error) {
	l.lme.WithError(err).Info(info)
}

func (l *LogMe) W(info, name string, field ...interface{}) {
	l.lme.WithField(name, field).Warn(info)
}

func (l *LogMe) Catch(err error) bool {
	if err != nil {
		l.E("Перехват ошибки", err)
		return false
	}
	return true
}
