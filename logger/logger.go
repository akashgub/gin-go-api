package logger

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

type logFormatLocal struct {
	TimeStamp    time.Time
	StatusCode   int
	Latency      time.Duration
	ClientIP     string
	Method       string
	Path         string
	ErrorMessage string
	RequestProto string
}

func FormatLogsJson(param gin.LogFormatterParams) string {
	params := &logFormatLocal{
		ClientIP:     param.ClientIP,
		TimeStamp:    param.TimeStamp,
		Method:       param.Method,
		Path:         param.Path,
		RequestProto: param.Request.Proto,
		StatusCode:   param.StatusCode,
		Latency:      param.Latency,
		ErrorMessage: param.ErrorMessage,
	}
	j, _ := json.Marshal(params)
	fmt.Println(string(j))
	return string(j)
}

func FormatLoags(param gin.LogFormatterParams) string {
	return fmt.Sprintf(" %s - [%s] %s %s %d\n",
		param.TimeStamp.Format(time.ANSIC), // Time
		param.Method,
		param.Path,
		param.Request.Proto,
		param.StatusCode,
	)
}
