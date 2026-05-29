package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"regexp"
)

type procedure struct {
	Parameter []string `json:"parameter"`
	SqlFile   string   `json:"Sql_file"`
	Usage     string   `json:"usage"`
}
type User_config struct {
	Username   string               `json:"username"`
	Password   string               `json:"password"`
	DbName     string               `json:"dbName"`
	Procedures map[string]procedure `json:"procedures"`
}

func ReadeConfig(name string) *User_config {

	r := regexp.MustCompile(`[^.]+\.json$`)

	if !r.MatchString(name) {
		fmt.Println("[-]", "this not a json file !!")
		return nil
	}
	config, err := os.Open(name)

	if err != nil {
		fmt.Println("[-]", err)
		return nil
	}
	defer config.Close()
	data, err := io.ReadAll(config)
	if err != nil {
		fmt.Println("[-]", err)
		return nil
	}

	var userConfig User_config

	err = json.Unmarshal(data, &userConfig)

	if err != nil {
		fmt.Println("[-]", err)
		return nil
	}

	return &userConfig
}
