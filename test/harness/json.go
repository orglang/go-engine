package harness

import (
	"encoding/json"
	"errors"
	"net/http"
)

// DecodeJSON decodes a response body and closes it before returning.
func DecodeJSON[T any](resp *http.Response) (result T, err error) {
	defer func() {
		err = errors.Join(err, resp.Body.Close())
	}()
	err = json.NewDecoder(resp.Body).Decode(&result)
	return result, err
}
