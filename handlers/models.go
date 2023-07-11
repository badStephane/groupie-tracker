package handlers

const baseUrl = "https://groupietrackers.herokuapp.com/api"

// type API struct {
// 	ID       int
// 	Artists  []Artist
// 	Relation MyRelations
// }

type MyArtist struct {
	ID           int      `json:"id"`
	Image        string   `json:"image"`
	Name         string   `json:"name"`
	Members      []string `json:"members"`
	CreationDate int      `json:"creationDate"`
	FirstAlbum   string   `json:"firstAlbum"`
	Locations    string   `json:"locations"`
	ConcertDates string   `json:"concertDates"`
	Relations    string   `json:"relations"`
}

// type Artist struct {
// 	ID           int      `json:"id"`
// 	Image        string   `json:"image"`
// 	Name         string   `json:"name"`
// 	Members      []string `json:"members"`
// 	CreationDate int      `json:"creationDate"`
// 	FirstAlbum   string   `json:"firstAlbum"`
// 	Relations    map[string][]string
// }

type MyLocation struct {
	ID        int      `json:"id"`
	Locations []string `json:"locations"`
	Dates     string   `json:"dates"`
}

type MyDate struct {
	ID    int      `json:"id"`
	Dates []string `json:"dates"`
}

type MyRelation struct {
	ID             int                 `json:"id"`
	DatesLocations map[string][]string `json:"datesLocations"`
}

type MyDates struct {
	Index []MyDate `json:"index"`
}

type MyRelations struct {
	Index []MyRelation `json:"index"`
}

type MyLocations struct {
	Index []MyLocation `json:"index"`
}
