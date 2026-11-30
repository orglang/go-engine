package harness

import (
	"encoding/json"
	"net/http"
)

// DecodeJSON decodes a response body and closes it before returning.
func DecodeJSON[T any](resp *http.Response) (T, error) {
	var result T
	defer resp.Body.Close()
	err := json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}
