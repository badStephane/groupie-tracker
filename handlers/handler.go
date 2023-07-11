package handlers

import (
	"log"
	"net/http"
	"text/template"
)

type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(404, w, r)
		return
	}

	files := []string{
		"./templates/index.html",
		"./templates/base-layout.html",
	}

	tmpl, err := template.ParseFiles(files...)
	if err != nil {
		ErrorHandler(500, w, r)
		log.Println(err.Error())
		return
	}
	err = tmpl.Execute(w, nil)
	if err != nil {
		log.Println(err.Error())
		ErrorHandler(500, w, r)
		return
	}
}

func ErrorHandler(num int, w http.ResponseWriter, r *http.Request) {
	var text, description string
	switch num {
	case 405:
		text = "Bad Method"
		description = "The requested method is not allowed for this resource."
	case 400:
		text = "Bad Request."
		description = "Please check the informations you entered"
	case 404:
		text = "Not Found."
		description = "The page you are looking for cannot be found."
	case 500:
		text = "Internal Server Error."
		description = "Something unexpected happened on the server."
	}
	files := []string{
		"./templates/index.html",
		"./templates/base-layout.html",
	}
	t, e := template.ParseFiles(files...)
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
