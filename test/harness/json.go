package harness

import (
	"encoding/json"
	"io"
)

func DecodeJSON[T any](body io.Reader) (T, error) {
	var result T
	err := json.NewDecoder(body).Decode(&result)
	return result, err
}
