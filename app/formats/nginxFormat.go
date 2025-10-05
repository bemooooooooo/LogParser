package formats

import (
	"app/storage"
	"errors"
	"regexp"
	"strconv"
	"time"
)

type NginxLog struct {
	storage.LogEntry
	Size      int
	Referer   string
	UserAgent string
}

func (log NginxLog) GetMessage() string {
	return "/nomessage/"
}

// 192.168.1.10 - - [30/Jul/2025:15:57:19 +0000] "GET /index.html HTTP/1.1" 200 1024 "http://example.com/start" "Mozilla/5.0 (Windows NT 10.0; Win64; x64)"
func (log NginxLog) String() string {
	return log.IP + " - - [" + log.Time.Format("30/Jul/2025:15:57:19 +0000") + "] " + `"` + log.Method + " " + log.Path + ` HTTP/1.1" ` + strconv.Itoa(log.Status) + " " + strconv.Itoa(log.Size) + ` "` + log.Referer + `" "` + log.UserAgent + `"`
}

func (log NginxLog) Parse(line string) (Log, error) {
	re := regexp.MustCompile(`^(?P<ip>\S+) - - \[(?P<time>.+?)\] "(?P<method>\S+) (?P<path>\S+) HTTP/\d\.\d" (?P<status>\d+) (?P<size>\d+) "(?P<referer>[^"]*)" "(?P<user_agent>[^"]*)"`)
	matches := re.FindStringSubmatch(line)
	if matches == nil {
		return nil, errors.New("неверный формат лога")
	}
	timeStr := matches[re.SubexpIndex("time")]
	logTime, err := time.Parse("02/Jan/2006:15:04:05 -0700", timeStr)
	if err != nil {
		return nil, err
	}
	size, e := strconv.Atoi(matches[re.SubexpIndex("size")])
	if e != nil {
		return nil, e
	}
	status, er := strconv.Atoi(matches[re.SubexpIndex("status")])
	if er != nil {
		return nil, er
	}
	return NginxLog{LogEntry: storage.LogEntry{
		IP:      matches[re.SubexpIndex("ip")],
		Time:    logTime,
		Method:  matches[re.SubexpIndex("method")],
		Path:    matches[re.SubexpIndex("path")],
		Status:  status,
		Message: "",
		Level:   "INFO"},
		Size:      size,
		Referer:   matches[re.SubexpIndex("referer")],
		UserAgent: matches[re.SubexpIndex("user_agent")],
	}, nil
}
