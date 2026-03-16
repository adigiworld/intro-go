package files

import (
	"fmt"
	"os"
)

func FilesHandler() {
	rootPath, _ := os.Getwd()
	content, err := ReadTextFile(rootPath + "/data/text.txt")

	if err != nil {
		fmt.Printf("Error Panic - %v", err)
	}
	fmt.Println(string(content))
	newContent := fmt.Sprintf("Original: %v\n\nDouble Content: %v\n%v", string(content), string(content), string(content))
	WriteToFile(rootPath+"/data/output.txt", newContent)
}
