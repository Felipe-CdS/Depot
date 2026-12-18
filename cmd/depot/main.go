package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"
	"nugu.dev/depot/internal/server"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Fail .env")
	}

	srv := server.New(
		os.Getenv("LOCKERS_PATH"),
		server.CallerSignatures{
			Basement: os.Getenv("BASEMENT_SIGNATURE"),
		},
	)

	fmt.Println("> Starting server... \n")

	if err := http.ListenAndServe(":3000", srv.Routes()); err != nil {
		log.Fatalln(err)
	}
}
