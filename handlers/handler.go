package handlers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"strconv"
	"text/template"
)

type err struct {
	ErrorNumber      int
	ErrorData        string
	ErrorDescription string
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	tmpl, err := template.ParseFiles("./templates/artist.html")
	if err != nil {
		ErrorHandler(404, w, r)
		return
	}
	//geting the id passed by value
	id, _ := strconv.Atoi(r.URL.Query()["id"][0])
	id--

	elem := Artist[id]
	fmt.Println(elem)
	//geting locations of the id

	//geting dates of the id
	elemLocation := getLocationData(id)
	fmt.Println("******************************")
	fmt.Println(elemLocation)

	//put the locations and the dates concerned in the new struc named "ArtistDetail"

	//Execute the new struc
	tmpl.Execute(w, Artist[id])
}
func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		ErrorHandler(404, w, r)
		return
	}
	tmpl, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		ErrorHandler(500, w, r)
		return
	}
	Artist = getArtistData()
	tmpl.Execute(w, Artist)
}

func getArtistData() []MyArtist {
	response, err := http.Get(baseUrl + "artists")
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	json.Unmarshal(body, &Artist)
	return Artist
}
func getLocationData(id int) []string {
	response, err := http.Get(baseUrl + "locations/" + strconv.Itoa(id))
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	json.Unmarshal(body, &Location)
	var slice []string

	slice = Location.Index[id].Locations
	return slice
}
func getDateData() MyDate {
	response, err := http.Get(baseUrl + "dates")
	if err != nil {
		log.Fatal(err)
	}
	defer response.Body.Close()
	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		log.Fatal(err)
	}
	json.Unmarshal(body, &Date)
	return Date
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
	t, e := template.ParseFiles("./templates/error.html")
	if e != nil {
		http.Error(w, "Internal Server Error", 500)
		return
	}
	w.WriteHeader(num)
	t.Execute(w, err{ErrorNumber: num, ErrorData: text, ErrorDescription: description})
}
