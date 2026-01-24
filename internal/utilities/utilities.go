package utilities

import (
	"regexp"
	"strings"
)

func RemoveLevelFromTitle(title string) string {
	replacer := strings.NewReplacer(
		"A级通缉令", "",
		"B级通缉令", "",
	)

	title = replacer.Replace(title)

	reg, err := regexp.Compile("[^a-zA-Z0-9\u4e00-\u9fa5]+")

	if err != nil {
		panic(err)
	}

	return reg.ReplaceAllString(title, "")
}
