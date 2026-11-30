package harness

import "net/http"

func NewAPIClient(baseURL string, client *http.Client) (*Client, error) {
	options := []ClientOption{}
	if client != nil {
		options = append(options, WithHTTPClient(client))
	}
	return NewClient(baseURL, options...)
}
