package formats

import (
	"app/parse"
	"app/stats"
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"
)

type Log interface {
	GetLevel() string
	GetTime() time.Time
	GetMessage() string
	GetStatus() int
	GetMethod() string
	GetPath() string
	String() string
	Parse(string) (Log, error)
}

type Filterer interface {
	Filter(parse.ARGS, *Log) bool
}

type FilterByLevel struct{}

func (f *FilterByLevel) Filter(args parse.ARGS, p *Log) bool {
	return args.Level != "" && args.Level == (*p).GetLevel()
}

type FilterByTime struct{}

func (f *FilterByTime) Filter(args parse.ARGS, p *Log) bool {
	check := (*p).GetTime()
	if args.Since == "" {
		return false
	}
	duration, _ := time.ParseDuration(args.Since)
	return check.After(check.Add(-1 * duration))
}

type FilterByMessage struct{}

func (f *FilterByMessage) Filter(args parse.ARGS, p *Log) bool {
	return args.SearchWord != "" && strings.Contains((*p).GetMessage(), args.SearchWord)
}

type FilterByStatus struct{}

func (f *FilterByStatus) Filter(args parse.ARGS, p *Log) bool {
	if args.StatusCode == 0 {
		return false
	}
	s := (*p).GetStatus()
	switch args.StatusCode {
	case 1:
		return 100 <= s && s <= 103
	case 2:
		return 200 <= s && s <= 226
	case 3:
		return 300 <= s && s <= 308
	case 4:
		return 400 <= s && s <= 499
	case 5:
		return 500 <= s && s <= 526
	default:
		return false
	}
}

type FilterByMethod struct{}

func (f *FilterByMethod) Filter(args parse.ARGS, p *Log) bool {
	if args.Method == "" {
		return false
	}
	return strings.EqualFold((*p).GetMethod(), args.Method)
}

type Printer interface {
	Print(string) (int, error)
}

type fmtPrint struct{}

func SetupFmtPrint() Printer {
	return fmtPrint{}
}

func (f fmtPrint) Print(s string) (int, error) {
	return fmt.Println(s)
}

type bufioPrint struct {
	writer bufio.Writer
}

func SetupBufioPrint(filename string) (Printer, os.File, error) {
	file, errorFile := os.OpenFile(filename, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0644)
	w := bufio.NewWriter(file)
	b := bufioPrint{writer: *w}
	if errorFile != nil {
		return bufioPrint{}, *file, errorFile
	}
	return b, *file, nil
}

func (b bufioPrint) Print(s string) (int, error) {
	return b.writer.WriteString(s)
}

func CollectStatistic(log Log, stat *stats.Statistic) {
	stat.Quantity++
	if log.GetLevel() != "" {
		_, exists := stat.QuantityByLevel[log.GetLevel()]
		if !exists {
			stat.QuantityByLevel[log.GetLevel()] = 1
		} else {
			stat.QuantityByLevel[log.GetLevel()]++
		}
	}
	if log.GetStatus() != 0 {
		_, exists := stat.QuantityByStatusCode[log.GetStatus()]
		if !exists {
			stat.QuantityByStatusCode[log.GetStatus()] = 1
		} else {
			stat.QuantityByStatusCode[log.GetStatus()]++
		}
	}
	if log.GetPath() != "" {
		_, exists := stat.TopRequests[log.GetPath()]
		if !exists {
			stat.TopRequests[log.GetPath()] = 1
		} else {
			stat.TopRequests[log.GetPath()]++
		}
	}
}

func MakeFilter(args parse.ARGS, log *Log, filters []Filterer) bool {
	var result bool = true
	for _, f := range filters {
		result = result && f.Filter(args, log)
	}
	return result
}

func Process(args parse.ARGS, log Log, filters []Filterer) (stats.Statistic, error) {
	if log == nil {
		return stats.Statistic{}, errors.New("ошибка определения формата логов")
	}
	file, errorFile := os.OpenFile(args.File, os.O_RDONLY, 0644)
	if errorFile != nil {
		return stats.Statistic{}, errorFile
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	var writer Printer
	stat := stats.NewStatistic()
	if args.Output != "" {
		var e error
		var filePrinter os.File
		writer, filePrinter, e = SetupBufioPrint(args.Output)
		if e != nil {
			return stats.Statistic{}, e
		}
		defer filePrinter.Close()
	} else {
		writer = SetupFmtPrint()
	}
	for scanner.Scan() {
		entry, err := log.Parse(scanner.Text())
		CollectStatistic(entry, stat)
		if err != nil {
			return stats.Statistic{}, err
		}
		if MakeFilter(args, &entry, filters) {
			writer.Print(entry.String())
		}
	}
	return *stat, nil
}
