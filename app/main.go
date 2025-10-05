package main

import (
	"app/formats"
	"app/parse"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	args := parse.Setup()
	stat, err := formats.Process(args, PickFormat(&args), PickFilter(&args))
	if err != nil {
		fmt.Println("Error: ", err.Error())
		panic(err)
	}
	switch args.Stats {
	case "level_frequency":
		stat.GetFrequencyByLevel()
	case "level":
		stat.GetQuantityByLevel()
	case "status_frequency":
		stat.GetFrequencyByStatusCode()
	case "status":
		stat.GetQuantityByStatusCode()
	case "request":
		stat.GetTopRequest()
	default:
		fmt.Println("Done!")
	}
}

func PickFormat(args *parse.ARGS) formats.Log {
	if args.Format != "" {
		switch args.Format {
		case "json":
			return formats.JsonLog{}
		case "nginx":
			return formats.NginxLog{}
		case "csv":
			return formats.CSVLog{}
		default:
			return nil
		}
	}
	file, _ := os.Open(args.File)
	defer file.Close()

	scanner := bufio.NewScanner(file)
	firstLine := ""
	if scanner.Scan() {
		firstLine = scanner.Text()
	}

	switch {
	case strings.HasPrefix(firstLine, "{"):
		return formats.JsonLog{}
	case strings.Contains(firstLine, "HTTP/1.1"):
		return formats.NginxLog{}
	default:
		return formats.CSVLog{}
	}
}

func PickFilter(args *parse.ARGS) []formats.Filterer {
	var result []formats.Filterer
	if args.SearchWord != "" {
		result = append(result, &formats.FilterByMessage{})
	}
	if args.Since != "" {
		result = append(result, &formats.FilterByTime{})
	}
	if args.StatusCode != 0 {
		result = append(result, &formats.FilterByStatus{})
	}
	if args.Level != "" {
		result = append(result, &formats.FilterByLevel{})
	}
	return result
}
