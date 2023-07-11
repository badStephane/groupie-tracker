package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
)

var Artist []MyArtist
var Locations MyLocations
var Dates MyDates
var Relations MyRelations



func GetArtistData() error {
	resp, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		return errors.New("error by get")
	}
	defer resp.Body.Close()

	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("error by ReadAll")
	}
	fmt.Println(body)
	json.Unmarshal(body, &Artist)
	fmt.Println(Artist)
	return nil
}
