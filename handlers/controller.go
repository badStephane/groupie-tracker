package handlers

import (
	"encoding/json"
	"errors"
	"io/ioutil"
	"net/http"
)

var Artist []MyArtist
var Location MyLocation
var Dates MyDate
var Relation MyRelation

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
	return nil
}

func GetDatesData() error {
	resp, err := http.Get(baseUrl + "/dates")
	if err != nil {
		return errors.New("Error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Error by ReadAll")
	}
	json.Unmarshal(bytes, &Dates)
	return nil
}

func GetLocationsData() error {
	resp, err := http.Get(baseUrl + "/locations")
	if err != nil {
		return errors.New("Error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Error by ReadAll")
	}
	json.Unmarshal(bytes, &Location)
	return nil
}

func GetRelationData() error {
	resp, err := http.Get(baseUrl + "/relation")
	if err != nil {
		return errors.New("Error by get")
	}
	defer resp.Body.Close()

	bytes, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return errors.New("Error by ReadAll")
	}
	json.Unmarshal(bytes, &Relation)
	return nil
}
