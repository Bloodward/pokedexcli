package pokeapi

import (
    "encoding/json"
    "io"
    "net/http"
)


func (c *Client) ListLocationAreas(pageURL *string) (LocationAreasResp, error) {
    url := baseURL + "/location-area"
    if pageURL != nil {
        url = *pageURL
    }


    if dat, ok := c.cache.Get(url); ok {
        locationAreasResp := LocationAreasResp{}
        if err := json.Unmarshal(dat, &locationAreasResp); err != nil {
            return LocationAreasResp{}, err
        }
        return locationAreasResp, nil
    }
    

    //cache miss make the request throuhg http new request etc.. 
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return LocationAreasResp{}, err
    }

    resp, err := c.httpClient.Do(req)
    if err != nil {
        return LocationAreasResp{}, err
    }

    defer resp.Body.Close()

    dat, err := io.ReadAll(resp.Body)
    if err != nil {
        return LocationAreasResp{}, err
    }

    locationAreasResp := LocationAreasResp{}
    if err := json.Unmarshal(dat, &locationAreasResp); err != nil {
        return LocationAreasResp{}, err
    }
    
    c.cache.Add(url, dat) //stores the raw bytes under the URL key
    return locationAreasResp, nil
}


