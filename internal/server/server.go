package server

import (
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"log"
	"net/http"
	"time"
)

type Server struct {
	Logger     *log.Logger
	HTTPServer *http.Server
}

func NewServer(logger *log.Logger) *Server {
	mux := http.NewServeMux()
	mux.HandleFunc("/upload", func(w http.ResponseWriter, r *http.Request) {
		handlers.UploadFile(logger, w, r) // передаём logger
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		handlers.GetHtml(logger, w, r)
	})

	server := &Server{
		Logger: logger,
		HTTPServer: &http.Server{
			Addr:         ":8080",
			Handler:      mux,
			ErrorLog:     logger,
			ReadTimeout:  5 * time.Second,
			WriteTimeout: 10 * time.Second,
			IdleTimeout:  15 * time.Second,
		},
	}

	return server
}
