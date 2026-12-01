package harness

import (
	"encoding/json"
	"errors"
	"net/http"
)

// DecodeJSON decodes a response body and closes it before returning.
func DecodeJSON[T any](resp *http.Response) (v T, err error) {
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()
	err = json.NewDecoder(resp.Body).Decode(&v)
	return v, err
}
