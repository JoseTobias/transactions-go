package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

const maxRequestBodySize = 1 << 20 // 1 MiB

func DecodeJSON[T any](
	w http.ResponseWriter,
	r *http.Request,
) (*T, error) {
	r.Body = http.MaxBytesReader(w, r.Body, maxRequestBodySize)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var request *T

	if err := decoder.Decode(&request); err != nil {
		return nil, err
	}

	if request == nil {
		return nil, errors.New("request body cannot be null")
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err != nil {
			return nil, err
		}

		return nil, errors.New("request body must contain a single JSON object")
	}

	return request, nil
}
