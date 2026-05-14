package logger

import (
	"log"
	"os"
)

var (
	InfoLogger  *log.Logger
	ErrorLogger *log.Logger
)

func InitLogger() error {

	file, err := os.OpenFile(
		"logs/app.log",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0666,
	)

	if err != nil {
		return err
	}

	InfoLogger = log.New(
		file,
		"[INFO] ",
		log.Ldate|log.Ltime,
	)

	ErrorLogger = log.New(
		file,
		"[ERROR] ",
		log.Ldate|log.Ltime|log.Lshortfile,
	)

	return nil
}
