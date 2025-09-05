package storage

import (
	"encoding/json"
	"errors"
	"os"
)

// WriteToFile serializes the given data structure to a JSON file.
// It uses generics to be able to handle any data type.
func WriteToFile[T any](path string, data T) error {
	bytes, err := json.MarshalIndent(data, "", "  ") // Pretty print JSON
	if err != nil {
		return err
	}
	return os.WriteFile(path, bytes, 0644)
}

// ReadFromFile deserializes a JSON file into the given data structure.
// It uses generics to be able to handle any data type.
// If the file does not exist, it creates it with a default zero value for the type.
func ReadFromFile[T any](path string) (T, error) {
	var data T // Zero value of type T

	bytes, err := os.ReadFile(path)
	if err != nil {
		// If the file doesn't exist, we create it with the zero value of T.
		if errors.Is(err, os.ErrNotExist) {
			// Write the zero value (e.g., empty slice) to the new file.
			if writeErr := WriteToFile(path, data); writeErr != nil {
				return data, writeErr
			}
			// Return the zero value, no error, as we've handled it.
			return data, nil
		}
		// For any other error, return it.
		return data, err
	}

	// If the file exists, unmarshal its contents.
	if err := json.Unmarshal(bytes, &data); err != nil {
		return data, err
	}

	return data, nil
}
