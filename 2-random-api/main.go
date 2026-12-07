package main

import (
	"fmt"
	"net/http"
)

func main() {
	router := http.NewServeMux()
	RegisterRandomHandler(router)

	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}

	if server.ListenAndServe() != nil {
		fmt.Println("Cant start server")
		return
	}
}
