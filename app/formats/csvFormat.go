package formats

import (
	"app/storage"
	"encoding/csv"
	"errors"
	"strings"
	"time"
)

type CSVLog struct {
	storage.LogEntry
}

func (log CSVLog) GetStatus() int {
	return -1
}

// 30/Jul/2025:15:57:19 +0000,ERROR,"Handle Error"
func (log CSVLog) Parse(line string) (Log, error) {
	r := csv.NewReader(strings.NewReader(line))
	record, err := r.Read()
	if err != nil {
		return nil, err
	}
	if len(record) < 3 {
		return nil, errors.New("неверный формат лога csv")
	}
	time, err := time.Parse("02/Jan/2006:15:04:05 -0700", record[0])
	if err != nil {
		return nil, err
	}
	return CSVLog{LogEntry: storage.LogEntry{Time: time, Level: record[1], Message: record[2]}}, nil
}
