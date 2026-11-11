package server

import (
	"log"
	"net/http"
	"time"

	"TODO_List/pkg/api"
	"TODO_List/pkg/db"
)

const defaultAddr = ":7540"

func Server(l *log.Logger, store *db.Store) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("./web")))

	api.Init(mux, store)

	return &http.Server{
		Addr:         defaultAddr,
		Handler:      mux,
		ErrorLog:     l,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  10 * time.Second,
	}
}
