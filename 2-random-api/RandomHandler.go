package main

import (
	"math/rand/v2"
	"net/http"
	"strconv"
)

type RandomHandler struct {
}

func RegisterRandomHandler(router *http.ServeMux) {
	handler := RandomHandler{}
	router.HandleFunc("/random", handler.Random())
}

func (handler *RandomHandler) Random() http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		n := rand.IntN(6) + 1
		if _, err := w.Write([]byte(strconv.Itoa(n))); err != nil {
			return
		}
	}
}
