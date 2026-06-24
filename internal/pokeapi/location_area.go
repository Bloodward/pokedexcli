package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func (c *Client) GetLocationArea(name string) (LocationAreaResp, error) {
	url := baseURL + "/location-area/" + name

	if dat, ok := c.cache.Get(url); ok {
		locationAreaResp := LocationAreaResp{}
		if err := json.Unmarshal(dat, &locationAreaResp); err != nil {
			return LocationAreaResp{}, err
		}
		return locationAreaResp, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return LocationAreaResp{}, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return LocationAreaResp{}, err
	}
	defer resp.Body.Close()

	dat, err := io.ReadAll(resp.Body)
	if err != nil {
		return LocationAreaResp{}, err
	}

	locationAreaResp := LocationAreaResp{}
	if err := json.Unmarshal(dat, &locationAreaResp); err != nil {
		return LocationAreaResp{}, err
	}

	c.cache.Add(url, dat)
	return locationAreaResp, nil
}
