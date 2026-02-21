package util

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
)

func ContainsRune(alphabet string, r rune) bool {
	for _, a := range alphabet {
		if a == r {
			return true
		}
	}
	return false
}

func WriteJSON(w http.ResponseWriter, response any) error {
	w.Header().Set("Content-Type", "application/json")

	bytes, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("failed to marhsal JSON response while writing JSON: %w", err)
	}

	_, err = w.Write(bytes)
	if err != nil {
		return fmt.Errorf("failed to write JSON response: %w", err)
	}

	return nil
}

func WritePNG(w http.ResponseWriter, response []byte) error {
	w.Header().Set("Content-Type", "image/png")

	_, err := w.Write(response)
	if err != nil {
		return fmt.Errorf("failed to write png response: %w", err)
	}

	return nil
}

func RGBAToPNGBytes(rgba *image.RGBA) ([]byte, error) {
	var buf bytes.Buffer

	err := png.Encode(&buf, rgba)
	if err != nil {
		return nil, fmt.Errorf("failed to encode rgba image data to png bytes")
	}

	return buf.Bytes(), nil
}
