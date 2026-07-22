package fileUtility

import (
	"os"
)

func Save(filename string, jsonValue []byte) error {

	err := os.WriteFile(filename, jsonValue, 0664)

	if err != nil {
		return err
	}

	return nil
}

func GetFromFile(filename string) ([]byte, error) {

	jsonReceive, err := os.ReadFile(filename)

	if err != nil {
		return nil, err
	}

	return jsonReceive, nil

}
