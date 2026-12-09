package verify

import (
	"fmt"
	"go/adv-demo/configs"
	"net/http"
)

type VerifyHandlerDependencies struct {
	*configs.Config
}

type VerifyHandler struct {
	*configs.Config
}

func NewVerifyHandler(router *http.ServeMux, dependencies VerifyHandlerDependencies) {
	handler := &VerifyHandler{
		Config: dependencies.Config,
	}
	router.HandleFunc("POST /email/send", handler.Send())
	router.HandleFunc("GET /email/verify/{hash}", handler.Verify())
}

func (handler *VerifyHandler) Send() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		fmt.Println("send")
	}
}

func (handler *VerifyHandler) Verify() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		fmt.Println("verify")
	}
}
