package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
)

func writeJSON(w http.ResponseWriter, status int, data any) error {
	var buffer bytes.Buffer

	encoder := json.NewEncoder(&buffer)
	if err := encoder.Encode(data); err != nil {
		return err
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	_, err := w.Write(buffer.Bytes())
	return err
}
