package harness

import (
	"encoding/json"
	"net/http"
)

func DecodeJSON[T any](resp *http.Response) (T, error) {
	var result T
	defer resp.Body.Close()
	err := json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}
