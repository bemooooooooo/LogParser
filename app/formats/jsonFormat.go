package formats

import (
	"app/storage"
	"encoding/json"
)

type JsonLog struct {
	storage.LogEntry
}

func (log JsonLog) Parse(line string) (Log, error) {
	var result JsonLog
	if e := json.Unmarshal([]byte(line), &result); e != nil {
		return nil, e
	}
	return result, nil
}
