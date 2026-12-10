package types

import (
	"encoding/json"
)

// Encode serializes data into JSON.
func Encode(data interface{}) ([]byte, error) {
	return json.Marshal(data)
}

// Decode deserializes JSON data.
func Decode(data []byte, value interface{}) error {
	return json.Unmarshal(data, value)
}
