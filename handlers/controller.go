package handlers

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
)

var Artist []MyArtist
var Locations MyLocations
var Dates MyDates
var Relations MyRelations

func GetArtistData() error {
	resp, err := http.Get(baseUrl + "/artist")
	if err != nil {
		return errors.New("Error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Error by ReadAll")
	}
	json.Unmarshal(bytes, &Artist)
	return nil
}
