package harness

import "net/http"

func NewAPIClient(baseURL string, client *http.Client) (*Client, error) {
	opts := []ClientOption{}
	if client != nil {
		opts = append(opts, WithHTTPClient(client))
	}
	return NewClient(baseURL, opts...)
}
