package main

import (
	"flexytest/db"
	"flexytest/handler"
	"fmt"
	"net/http"
)

func main() {
	// Connect to the database
	conn := db.ConnectDB()

	// declare the REST server and its routes
	restServer := http.NewServeMux()

	activationHandler := handler.NewActivationHandler(conn)
	restServer.HandleFunc("POST /activations", activationHandler.ActivateHandler)

	// start the server
	fmt.Println("Server is running on port 8080...")
	http.ListenAndServe(":8080", restServer)
}
