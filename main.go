package main

import (
	"net/http"
)

func main() {

	mux := http.NewServeMux()
	mux.HandleFunc("/", Hellohandler)

	mux.HandleFunc("/hi", Haihandler)

	mux.HandleFunc("/request", Requesthandler)

	mux.HandleFunc("/sayhello", SayHellohandler)
	mux.HandleFunc("/Multiple", MultipleParameterhandler)
	mux.HandleFunc("/multipleQuery", MultipleParameterValueHandler)
	mux.HandleFunc("/requestheader", RequestHeaderHandler)

	server := http.Server{
		Addr:    "localhost:8080",
		Handler: mux,
	}

	err := server.ListenAndServe()
	if err != nil {
		panic(err)
	}

}
