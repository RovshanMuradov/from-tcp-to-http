package request

import (
	"errors"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	// 1. Читаем весь запрос в память
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	// 2. Находим первую строку (до первого \r\n)
	fullText := string(data)
	lines := strings.Split(fullText, "\r\n")
	if len(lines) < 1 {
		return nil, errors.New("empty request")
	}

	// 3. Парсим request-line (первую строку)
	reqLine, err := parseRequestLine(lines[0])
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *reqLine,
	}, nil
}

func parseRequestLine(line string) (*RequestLine, error) {

	// 1. Разбиваем на 3 части: method, target, version
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, errors.New("invalid request-line")
	}

	// 2. Валидация метода
	method := parts[0]
	if !isValidMethod(method) { // Только A-Z
		return nil, errors.New("invalid method")
	}

	// Валидация версии HTTP
	if !strings.HasPrefix(parts[2], "HTTP/") {
		return nil, errors.New("invalid HTTP version format")
	}
	version := strings.TrimPrefix(parts[2], "HTTP/")
	if version != "1.1" {
		return nil, errors.New(("unsupported HTTP version"))
	}

	return &RequestLine{
		Method:        method,
		RequestTarget: parts[1],
		HttpVersion:   version,
	}, nil
}

func isValidMethod(method string) bool {
	if len(method) == 0 {
		return false
	}
	for _, ch := range method {
		if ch < 'A' || ch > 'Z' {
			return false
		}
	}
	return true
}
