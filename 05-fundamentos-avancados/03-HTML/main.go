package main

import (
	"log"
	"net/http"
	"html/template"
)

var temp *template.Template

type User struct {
	Nome string
	Email string
}

func main() {
	temp = template.Must(template.ParseGlob("*.html"))

	http.HandleFunc("/home", func(w http.ResponseWriter, r *http.Request) {
		u := User{"Pedro", "pedrocvaranda@gmail.com"}
		
		temp.ExecuteTemplate(w, "home.html", u)
	})
	log.Fatal(http.ListenAndServe(":5000", nil))
}
