package app

import (
	"bytes"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/martyushova/pull-request/internal/api"
	"io"
	"log"
	"net/http"
	"time"
)

func runServer(server *api.Server) {
	r := gin.Default()

	r.Use(FullLoggerMiddleware())

	api.RegisterHandlers(r, server)

	s := &http.Server{
		Handler: r,
		Addr:    "0.0.0.0:8080",
	}

	log.Fatal(s.ListenAndServe())
}

// LogEntry - структура для логирования
type LogEntry struct {
	Timestamp    time.Time     `json:"timestamp"`
	ClientIP     string        `json:"client_ip"`
	Method       string        `json:"method"`
	Path         string        `json:"path"`
	QueryParams  string        `json:"query_params,omitempty"`
	StatusCode   int           `json:"status_code"`
	ResponseSize int           `json:"response_size"`
	Duration     time.Duration `json:"duration_ms"`
	UserAgent    string        `json:"user_agent"`
	RequestID    string        `json:"request_id,omitempty"`
	Headers      http.Header   `json:"headers,omitempty"`
	RequestBody  interface{}   `json:"request_body,omitempty"`
	ResponseBody interface{}   `json:"response_body,omitempty"`
	Errors       []string      `json:"errors,omitempty"`
}

// bodyLogWriter для перехвата тела ответа
type bodyLogWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w bodyLogWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func FullLoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Перехватываем тело запроса
		var requestBody interface{}
		if c.Request.Method == "POST" || c.Request.Method == "PUT" || c.Request.Method == "PATCH" {
			bodyBytes, _ := io.ReadAll(c.Request.Body)
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

			// Пытаемся распарсить JSON, если это JSON
			if json.Valid(bodyBytes) {
				json.Unmarshal(bodyBytes, &requestBody)
			} else {
				requestBody = string(bodyBytes)
			}
		}

		// Перехватываем тело ответа
		blw := &bodyLogWriter{
			body:           bytes.NewBufferString(""),
			ResponseWriter: c.Writer,
		}
		c.Writer = blw

		// Обрабатываем запрос
		c.Next()

		// Перехватываем тело ответа
		var responseBody interface{}
		responseBytes := blw.body.Bytes()
		if json.Valid(responseBytes) {
			json.Unmarshal(responseBytes, &responseBody)
		} else {
			responseBody = string(responseBytes)
		}

		// Собираем ошибки
		var errors []string
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				errors = append(errors, err.Error())
			}
		}

		// Создаем запись лога
		logEntry := LogEntry{
			Timestamp:    start,
			ClientIP:     c.ClientIP(),
			Method:       c.Request.Method,
			Path:         c.Request.URL.Path,
			QueryParams:  c.Request.URL.RawQuery,
			StatusCode:   c.Writer.Status(),
			ResponseSize: c.Writer.Size(),
			Duration:     time.Since(start),
			UserAgent:    c.Request.UserAgent(),
			Headers:      c.Request.Header,
			RequestBody:  requestBody,
			ResponseBody: responseBody,
			Errors:       errors,
		}

		// Логируем в JSON формате
		logJSON, _ := json.Marshal(logEntry)
		log.Printf("%s\n", string(logJSON))
	}
}
