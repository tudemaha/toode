package server

import (
	"log"
	"net/http"
	"os"
)

func StartServer() {
	log.Println("INFO: StartServer: server is starting")

	log.Println("INFO: StartServer: server started successfully")
	http.ListenAndServe(":"+os.Getenv("PORT"), nil)
}
