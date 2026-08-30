package protocol

import "github.com/MarmulevSemyon/distributed-grep/internal/grep"

// GrepRequest описывает задание, которое coordinator отправляет worker-серверу.
type GrepRequest struct {
	Pattern    string     `json:"pattern"`
	Flags      grep.Flags `json:"flags"`
	LineOffset int        `json:"line_offset"`
	Data       string     `json:"data"`
}

// GrepResponse описывает результат обработки задания worker-сервером.
type GrepResponse struct {
	OK    bool        `json:"ok"`
	Lines []grep.Line `json:"lines,omitempty"`
	Count int         `json:"count,omitempty"`
	Error string      `json:"error,omitempty"`
}
