package main

import (
	"fmt"
	"net/http"
	"resfull-api/helper"

	"github.com/julienschmidt/httprouter"
)


func main() {
	fmt.Println("Starting the application...")


	routes := httprouter.New()

	routes.GET("/",func(w http.ResponseWriter, r *http.Request, p httprouter.Params) {
		fmt.Fprint(w, "Welcome.....")
	})

	server := http.Server{Addr: "localhost:8888", Handler: routes}

	err := server.ListenAndServe()
	helper.PanicIfErr(err)
}