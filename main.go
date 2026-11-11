package main

import (
	"log"
	"os"

	"TODO_List/pkg/db"
	"TODO_List/pkg/server"
)

func main() {
	store, err := db.NewStore("scheduler.db")
	if err != nil {
		log.Fatal(err)
	}

	defer store.Close()

	logger := log.New(os.Stdout, "INFO:", log.LstdFlags)
	serv := server.Server(logger, store)
	if err = serv.ListenAndServe(); err != nil {
		logger.Println(err)
	}
}
