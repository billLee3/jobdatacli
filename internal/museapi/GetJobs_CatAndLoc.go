package museapi

import (
	"encoding/json"
	"io"
	"net/http"
)

// GONNA RUN INTO A FUNTION SIGNATURE ISSUE HERE POTENTIALLY
func (c *Client) GetJobsByCategoryAndLocation(category, location, pageNum string) (MuseJobResp, error) {
	url := baseURL + "?category=" + category + "&location=" + location + "&page=" + pageNum
	if category == "" {
		url = baseURL + "?location=" + location + "&page=" + pageNum
	}
	if location == "" {
		url = baseURL + "?category=" + category + "&page=" + pageNum
	}

	//CACHE IMPLEMENTATION

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return MuseJobResp{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return MuseJobResp{}, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return MuseJobResp{}, err
	}

	var museJobResp MuseJobResp
	err = json.Unmarshal(data, &museJobResp)
	if err != nil {
		return MuseJobResp{}, err
	}

	//Add to cache
	return museJobResp, nil

}
