package utils

import (
	"io/ioutil"
)

func ExtractPDF(filePath string) string {
	// Dummy for now, replace with real PDF reader later
	content, _ := ioutil.ReadFile(filePath)
	return string(content)
}
