package storage

import (
	"strconv"
	"time"
)

type LogEntry struct {
	Time    time.Time `json:"time"`
	Level   string    `json:"level"`
	Message string    `json:"message"`

	// Web logs:
	IP     string `json:"ip,omitempty"`
	Method string `json:"method,omitempty"`
	Path   string `json:"path,omitempty"`
	Status int    `json:"status,omitempty"`
}

func (log LogEntry) GetMethod() string {
	return log.Method
}

func (log LogEntry) GetIP() string {
	return log.IP
}

func (log LogEntry) GetLevel() string {
	return log.Level
}

func (log LogEntry) GetTime() time.Time {
	return log.Time
}

func (log LogEntry) GetMessage() string {
	return log.Message
}

func (log LogEntry) GetStatus() int {
	return log.Status
}

func (log LogEntry) GetPath() string {
	return log.Path
}

func (log LogEntry) String() string {
	return log.Time.String() + " " + log.Level + " " + log.Message + " " + log.IP + " " + log.Method + " " + log.Path + " " + strconv.Itoa(log.Status)
}
