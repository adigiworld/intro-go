package files

import "os"

func ReadTextFile(filename string) ([]byte, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	} else {
		return content, err
	}

}
