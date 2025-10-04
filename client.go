package lrac

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const BaseURL = "https://use-land-property-data.service.gov.uk/api/v1"

type Client struct {
	APIKey string
}

func NewClient(APIKey string) *Client {
	return &Client{APIKey: APIKey}
}

func (c *Client) Datasets() (*DatasetsResponse, error) {
	u, err := url.Parse(fmt.Sprintf("%s/datasets", BaseURL))
	if err != nil {
		return nil, err
	}
	dr := &DatasetsResponse{}
	return dr, c.request(u, dr)
}

func (c *Client) Dataset(datasetName string) (*DatasetResponse, error) {
	u, err := url.Parse(fmt.Sprintf("%s/datasets/%s", BaseURL, datasetName))
	if err != nil {
		return nil, err
	}
	dr := &DatasetResponse{}
	return dr, c.request(u, dr)
}

func (c *Client) DatasetFileDownloadLink(datasetName string, fileName string) (*DatasetFileDownloadLink, error) {
	u, err := url.Parse(fmt.Sprintf("%s/datasets/%s/%s", BaseURL, datasetName, fileName))
	if err != nil {
		return nil, err
	}
	dfdl := &DatasetFileDownloadLink{}
	return dfdl, c.request(u, dfdl)
}

func (c *Client) DatasetHistory(datasetName string) (*DatasetHistoryResponse, error) {
	u, err := url.Parse(fmt.Sprintf("%s/datasets/history/%s", BaseURL, datasetName))
	if err != nil {
		return nil, err
	}
	dhr := &DatasetHistoryResponse{}
	return dhr, c.request(u, dhr)
}

func (c *Client) DatasetHistoryFileDownloadLink(datasetName string, fileName string) (*DatasetHistoryFileDownloadLink, error) {
	u, err := url.Parse(fmt.Sprintf("%s/datasets/history/%s/%s", BaseURL, datasetName, fileName))
	if err != nil {
		return nil, err
	}
	dhfdl := &DatasetHistoryFileDownloadLink{}
	return dhfdl, c.request(u, dhfdl)
}

func (c *Client) baseReq(u *url.URL) *http.Request {
	return &http.Request{
		URL: u,
		Header: http.Header{
			"Content-Type":  {"application/json"},
			"Authorization": {c.APIKey},
		},
		Method: http.MethodGet,
	}
}

func (c *Client) request(u *url.URL, as interface{}) error {
	r := c.baseReq(u)
	res, err := http.DefaultClient.Do(r)
	if err != nil {
		return err
	}
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%s: %s", res.Status, string(b))
	}
	defer func() { _ = res.Body.Close() }()
	return json.NewDecoder(res.Body).Decode(as)
}
