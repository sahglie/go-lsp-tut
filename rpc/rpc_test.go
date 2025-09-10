package rpc_test

import (
	"testing"

	"educationalsp/rpc"
)

type EncodingExample struct {
	Testing bool
}

func TestEncode(t *testing.T) {
	expected := "Content-Length: 16\r\n\r\n{\"Testing\":true}"
	actual := rpc.EncodeMessage(EncodingExample{Testing: true})

	if expected != actual {
		t.Fatalf("Got %s Expected %s\n", actual, expected)
	}
}

func TestDecode(t *testing.T) {
	incomingMsg := "Content-Length: 17\r\n\r\n{\"Method\":\"true\"}"
	method, content, err := rpc.DecodeMessage([]byte(incomingMsg))
	if err != nil {
		t.Fatal(err)
	}

	if len(content) != 17 {
		t.Fatalf("Expected len 17 got %d\n", len(content))
	}

	if method != "true" {
		t.Fatalf("Expected 'true' got %s\n", method)
	}
}
