package parser

import (
	"strings"
)

func GetFunction(value string) (name string, parameter []string) {

	i := 0

	if strings.Index(value, "(") == -1 {
		return "", make([]string, 0)
	}
	tempParams := ""
	//read name
	for ; value[i] != '('; i++ {
		name += string(value[i])
	}
	name = strings.TrimSpace(name)
	if name == "" {
		return "", make([]string, 0)
	}

	//read parameters
	for i = i + 1; i < len(value) && value[i] != ')'; i++ {
		tempParams += string(value[i])
	}

	if strings.TrimSpace(tempParams) == "" && strings.Index(tempParams, ",") == -1 {
		return name, make([]string, 0)
	}

	parmas := strings.Split(tempParams, ",")
	for i, _ := range parmas {
		parmas[i] = strings.TrimSpace(parmas[i])
	}

	return name, parmas
}
