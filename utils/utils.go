package utils

import (
	"fmt"
	"io"
	"os"
)

func ReadeFile(path string) string {
	f, err := os.Open(path)

	if err != nil {
		fmt.Println("[-]", err)
		return ""
	}
	defer f.Close()

	data, err := io.ReadAll(f)
	if err != nil {
		fmt.Println("[-]", err)
		return ""
	}
	return string(data)
}
