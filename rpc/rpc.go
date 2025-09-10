// Package rpc
package rpc

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

func EncodeMessage(msg any) string {
	content, err := json.Marshal(msg)
	if err != nil {
		panic(err)
	}

	return fmt.Sprintf("Content-Length: %d\r\n\r\n%s", len(content), content)
}

type BaseMessage struct {
	Method string `json:"method"`
}

func DecodeMessage(msg []byte) (string, []byte, error) {
	header, content, found := bytes.Cut(msg, []byte{'\r', '\n', '\r', '\n'})
	if !found {
		return "", nil, errors.New("rpc.DecodeMessage: did not find separator")
	}

	// Content-Length: <number>
	lenBytes := header[len("Content-Length: "):]
	contentLength, err := strconv.Atoi(string(lenBytes))
	if err != nil {
		return "", nil, err
	}

	var base BaseMessage
	if err := json.Unmarshal(content[:contentLength], &base); err != nil {
		return "", nil, err
	}

	return base.Method, content, nil
}

func Split(data []byte, _ bool) (advance int, token []byte, err error) {
	header, content, found := bytes.Cut(data, []byte{'\r', '\n', '\r', '\n'})
	if !found {
		return 0, nil, nil
	}

	lenBytes := header[len("Content-Length: "):]
	lenContent, err := strconv.Atoi(string(lenBytes))
	if err != nil {
		return 0, nil, err
	}

	// we haven't receieved all the content yet
	if len(content) < lenContent {
		return 0, nil, nil
	}

	lenTotal := len(header) + 4 + lenContent
	return lenTotal, data[:lenTotal], nil
}
