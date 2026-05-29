package main

import (
	"fmt"
	"os/exec"
	"ps_cli/config"
	"ps_cli/parser"
	"ps_cli/utils"
	"regexp"
	"strings"

	flag "github.com/spf13/pflag"
)

var command string
var config_file string
var request string

var showProcedures bool

func main() {

	if !parsFlag() {
		return
	}

	conf := config.ReadeConfig(config_file)
	if showProcedures {
		showAllProcedures(conf)
		return
	}
	if command != "" {
		fmt.Println(exePsql(conf, command))

	} else if request != "" {
		fname, parameter := parser.GetFunction(request)

		procedure, ok := conf.Procedures[fname]
		if !ok {
			fmt.Println("[-] no such procedure...")
			return
		}

		if len(procedure.Parameter) != len(parameter) {
			fmt.Println("[-] parameter length mismatch...")
			return
		}
		command := ""
		sql := HandleRequest(procedure.SqlFile)
		if len(parameter) != 0 {

			command = fmt.Sprintf(sql, strings.Join(parameter[:], ""))
		} else {
			command = sql
		}

		fmt.Println(exePsql(conf, command))

	}

}
func showAllProcedures(conf *config.User_config) {
	for p := range conf.Procedures {
		fmt.Println("name: ", p)
		r, _ := conf.Procedures[p]
		fmt.Println("usage: ", r.Usage)
		fmt.Println("parameters: ", r.Parameter)
		fmt.Println()
	}

	return
}
func HandleRequest(sql string) string {
	r := regexp.MustCompile("[^.]+\\.sql$")
	isSqlFile := r.MatchString(sql)
	if isSqlFile {
		return utils.ReadeFile(sql)
	}

	return sql
}

func exePsql(conf *config.User_config, command string) string {
	cmd := exec.Command("psql", "-A", "-U", conf.Username, "-w", conf.Password,
		"-d", conf.DbName, "-t", "-c", command)

	output, err := cmd.Output()

	if err != nil {
		fmt.Println("[-] error ", err)
		return ""
	}
	data := strings.Split(string(output), "\n")

	data = data[0:len(data)]
	result := make([]string, 0)
	for d, _ := range data {
		data[d] = strings.Replace(data[d], "\"", "", -1)
		if data[d] != "" {
			result = append(result, data[d])
		}
	}
	return strings.Join(result, "\n")
}

func parsFlag() bool {
	flag.StringVarP(&command, "command", "c", "", "Sql Command")
	flag.StringVarP(&request, "request", "r", "", "request procedures in config file")
	flag.StringVar(&config_file, "config", "./config.json", "path to config file")
	flag.BoolVarP(&showProcedures, "show-procedures", "p", false, "show procedure list")
	flag.Parse()

	if command == "" && request == "" {
		fmt.Println("[-] --command or --request is required")
		return false
	}

	return true
}
