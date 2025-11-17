package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	flog, err := os.OpenFile(`server.log`, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		log.Fatal(err)
	}
	defer flog.Close()
	logger := log.New(flog, "SERVER: ", log.LstdFlags|log.Lshortfile)
	s := server.NewServer(logger)
	if err := s.HTTPServer.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
