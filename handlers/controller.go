package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
)

var Artist []MyArtist
var Locations MyLocation
var Dates MyDate
var Relations MyRelation

func GetArtistData() error {
	resp, err := http.Get(baseUrl + "/artists")
	if err != nil {
		return errors.New("Error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Error by ReadAll")
	}
	json.Unmarshal(bytes, &Artist)
	fmt.Println(Artist)
	return nil
}
