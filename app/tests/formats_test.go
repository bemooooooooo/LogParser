package tests

import (
	"app/formats"
	"app/parse"
	"app/storage"
	"bufio"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func equalResult(correctResult []formats.Log, args parse.ARGS) bool {
	file, errorFile := os.OpenFile(args.Output, os.O_RDONLY, 0644)
	if errorFile != nil {
		return false
	}
	defer file.Close()
	var log formats.Log
	switch args.Format {
	case "json":
		log = formats.JsonLog{}
	case "nginx":
		log = formats.NginxLog{}
	case "csv":
		log = formats.CSVLog{}
	}
	scanner := bufio.NewScanner(file)
	i := 0
	for scanner.Scan() {
		entry, err := log.Parse(scanner.Text())
		if entry == correctResult[i] {
			if err != nil {
				return false
			}
		} else {
			return false
		}
		i++
	}
	return true
}

func convertSlice[T formats.Log](slice []T) []formats.Log {
	result := make([]formats.Log, len(slice))
	for i, v := range slice {
		result[i] = v
	}
	return result
}

func TestCSVLine(t *testing.T) {
	s := `30/Jul/2025:15:57:19 +0000,ERROR,"Handle Error"`
	a := formats.CSVLog{}
	w, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:57:19 +0000")
	exp := formats.CSVLog{LogEntry: storage.LogEntry{Time: w, Level: "ERROR", Message: "Handle Error"}}
	fmt.Println(exp.String())
	result, err := a.Parse(s)
	assert.Nil(t, err)
	assert.Equal(t, exp, result)
}

func TestCSVFile(t *testing.T) {
	a := parse.ARGS{
		File:       "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\test_csv_logs.csv",
		Level:      "ERROR",
		Format:     "csv",
		Stats:      "",
		SearchWord: "",
		Output:     "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\out_csv.log",
		Since:      "",
		StatusCode: 0,
	}
	b := formats.CSVLog{}
	formats.Process(a, b, []formats.Filterer{&formats.FilterByLevel{}})
	w1, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:57:19 +0000")
	w2, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:59:21 +0000")
	var exp = []formats.CSVLog{{LogEntry: storage.LogEntry{Time: w1, Level: "ERROR", Message: "Handle Error"}}, {LogEntry: storage.LogEntry{Time: w2, Level: "ERROR", Message: "Handle Error"}}}
	assert.True(t, equalResult(convertSlice(exp), a))
}

func TestJSONFile(t *testing.T) {
	a := parse.ARGS{
		File:       "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\test_json_logs.log",
		Level:      "ERROR",
		Format:     "json",
		Stats:      "",
		SearchWord: "",
		Output:     "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\out_json.log",
		Since:      "",
		StatusCode: 0,
	}
	b := formats.JsonLog{}
	formats.Process(a, b, []formats.Filterer{&formats.FilterByLevel{}})
	w1, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:57:19 +0000")
	w2, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:16:58:20 +0000")
	var exp = []formats.JsonLog{{LogEntry: storage.LogEntry{
		Time:    w1,
		Level:   "ERROR",
		Message: "There was an error processing the request",
		Method:  "GET",
		Path:    "/api/getcourses"}},
		{LogEntry: storage.LogEntry{
			Time:    w2,
			Level:   "ERROR",
			Message: "There was an error processing the request",
			Method:  "GET",
			Path:    "/api/getcourses"}},
	}
	assert.True(t, equalResult(convertSlice(exp), a))
}

func TestNGINXFile(t *testing.T) {
	a := parse.ARGS{
		File:       "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\test_nginx_logs.log",
		Level:      "",
		Format:     "nginx",
		Stats:      "",
		Method:     "GET",
		SearchWord: "",
		Output:     "C:\\Users\\PC\\source\\repos\\go_project\\LogParser\\app\\tests\\out_nginx.log",
		Since:      "",
		StatusCode: 0,
	}
	b := formats.NginxLog{}
	formats.Process(a, b, []formats.Filterer{&formats.FilterByMethod{}})
	w1, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:57:19 +0000")
	w2, _ := time.Parse("02/Jan/2006:15:04:05 -0700", "30/Jul/2025:15:57:20 +0000")
	var exp = []formats.NginxLog{{LogEntry: storage.LogEntry{
		IP:      "192.168.1.10",
		Time:    w1,
		Method:  "GET",
		Path:    "/index.html",
		Status:  200,
		Message: "",
		Level:   "INFO"},
		Size:      1024,
		Referer:   "http://example.com/start",
		UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"},
		{LogEntry: storage.LogEntry{
			IP:      "192.168.1.10",
			Time:    w2,
			Method:  "GET",
			Path:    "/index.html",
			Status:  404,
			Message: "",
			Level:   "INFO"},
			Size:      1024,
			Referer:   "http://example.com/start/api/result",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"},
	}
	assert.True(t, equalResult(convertSlice(exp), a))
}
