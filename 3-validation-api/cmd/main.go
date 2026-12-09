package main

import (
	"fmt"
	"go/adv-demo/configs"
	"go/adv-demo/internal/auth"
	"go/adv-demo/internal/verify"
	"net/http"
)

func main() {
	config := configs.LoadConfig()
	router := http.NewServeMux()
	auth.NewAuthHandler(router, auth.AuthHandlerDependencies{
		Config: config,
	})
	verify.NewVerifyHandler(router, verify.VerifyHandlerDependencies{
		Config: config,
	})

	server := http.Server{
		Addr:    ":8081",
		Handler: router,
	}

	fmt.Println("Server is listening on port 8081")

	server.ListenAndServe()
}
