package parse

import (
	"flag"
)

type ARGS struct {
	File       string
	Level      string
	Format     string
	Stats      string
	SearchWord string
	Output     string
	Since      string
	Method     string
	StatusCode int
}

func Setup() ARGS {
	var a ARGS
	flag.StringVar(&a.File, "file", "", "A file to parse")
	flag.StringVar(&a.Level, "level", "", "Level of logs to parse")
	flag.StringVar(&a.Format, "format", "", "Format of logs")
	flag.StringVar(&a.Stats, "stats", "", "Statistic by some value")
	flag.StringVar(&a.SearchWord, "search", "", "A string to search in logs")
	flag.StringVar(&a.Output, "output", "", "A file to output logs")
	flag.StringVar(&a.Since, "since", "", "A time from start parse logs")
	flag.IntVar(&a.StatusCode, "status", 0, "To filter web-logs by status code (1=1xx, 2=2xx, 3=3xx, 4=4xx, 5=5xx)")
	flag.StringVar(&a.Method, "method", "", "To filter web-logs by method")
	flag.Parse()
	return a
}
