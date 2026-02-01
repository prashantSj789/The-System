package main

import (
	"fmt"
	"log"
)

func main() {
	fmt.Println("Hello, World")
    store, err := NewPostgresStore()
	if err != nil {
		log.Println("Error initializing PostgresStore:", err)
		return
	}

	defer func() {
		if err := store.Close(); err != nil {
			log.Println("Error closing DB:", err)
		} else {
			log.Println("Database connection closed")
		}
	}()
    err = store.Init()
	if err != nil {
		log.Println("Error during AutoMigrate:", err)
		return
	}
	log.Println("Database initialized successfully")
}
