package server

import (
	"fmt"
	"net/http"
	"text/template"
)

func Server() {
	server := http.NewServeMux()

	server.HandleFunc("/api/subjects", GetAllSubjects)
	server.HandleFunc("/api/subjects/new", PostSubject)
	server.HandleFunc("/hello", func(w http.ResponseWriter, r *http.Request) {
		html, err := template.ParseFiles("templates/index.tmpl")
		if err != nil {
			w.WriteHeader(http.StatusInternalServerError)
			w.Write([]byte("Internal Server Error"))
			return
		}
		html.Execute(w, GetSubjects())
		// w.Write([]byte("Hello from go server!!!"))

	})
	fs := http.FileServer(http.Dir("./public"))
	server.Handle("/", fs)
	err := http.ListenAndServe(":8080", server)
	if err != nil {
		fmt.Println("Error occur while starting server...")
	}

}
