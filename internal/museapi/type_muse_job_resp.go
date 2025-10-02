package museapi

import "time"

type MuseJobResp struct {
	Page         int  `json:"page"`
	PageCount    int  `json:"page_count"`
	ItemsPerPage int  `json:"items_per_page"`
	Took         int  `json:"took"`
	TimedOut     bool `json:"timed_out"`
	Total        int  `json:"total"`
	Results      []struct {
		Contents        string    `json:"contents"`
		Name            string    `json:"name"`
		Type            string    `json:"type"`
		PublicationDate time.Time `json:"publication_date"`
		ShortName       string    `json:"short_name"`
		ModelType       string    `json:"model_type"`
		ID              int       `json:"id"`
		Locations       []struct {
			Name string `json:"name"`
		} `json:"locations"`
		Categories []struct {
			Name string `json:"name"`
		} `json:"categories"`
		Levels []struct {
			Name      string `json:"name"`
			ShortName string `json:"short_name"`
		} `json:"levels"`
		Tags []any `json:"tags"`
		Refs struct {
			LandingPage string `json:"landing_page"`
		} `json:"refs"`
		Company struct {
			ID        int    `json:"id"`
			ShortName string `json:"short_name"`
			Name      string `json:"name"`
		} `json:"company"`
	} `json:"results"`
	Aggregations struct {
	} `json:"aggregations"`
}
