package auth

import (
	"fmt"
	"go/adv-demo/configs"
	"go/adv-demo/pkg/response"
	"net/http"
)

type AuthHandlerDependencies struct {
	*configs.Config
}

type AuthHandler struct {
	*configs.Config
}

func NewAuthHandler(router *http.ServeMux, dependencies AuthHandlerDependencies) {
	handler := &AuthHandler{
		Config: dependencies.Config,
	}
	router.HandleFunc("POST /auth/register", handler.Register())
	router.HandleFunc("POST /auth/login", handler.Login())
}

func (handler *AuthHandler) Register() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		fmt.Println("register")
	}
}

func (handler *AuthHandler) Login() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		fmt.Println(handler.Config.Auth.Secret)
		fmt.Println("login")
		res := LoginResponse{
			Token: "123",
		}
		response.Json(w, res, 201)
	}
}
