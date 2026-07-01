package jsonrpc

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"
)

func TestClientServer(t *testing.T) {
	ac, bc := makeServerClientConn()

	t.Cleanup(func() {
		ac.Close()
		bc.Close()
	})

	a := NewClientServer(ac, simpleHandler{})
	b := NewClientServer(bc, simpleHandler{})

	go a.Handle()
	go b.Handle()

	for n, test := range [...]struct {
		Method   string
		Params   any
		Response json.RawMessage
		Error    error
	}{
		{
			Method: "unknown",
			Error:  ErrUnknownEndpoint,
		},
		{
			Method:   "add",
			Params:   [2]int{5, 6},
			Response: json.RawMessage{'1', '1'},
		},
	} {
		if resp, err := a.Request(test.Method, test.Params); !errors.Is(test.Error, err) {
			t.Errorf("test %d.1: expecting error %s, got %s", n+1, test.Error, err)
		} else if !bytes.Equal(test.Response, resp) {
			t.Errorf("test %d.1: expecting response %s, got %s", n+1, test.Response, resp)
		}

		if resp, err := b.Request(test.Method, test.Params); !errors.Is(test.Error, err) {
			t.Errorf("test %d.2: expecting error %s, got %s", n+1, test.Error, err)
		} else if !bytes.Equal(test.Response, resp) {
			t.Errorf("test %d.2: expecting response %s, got %s", n+1, test.Response, resp)
		}
	}
}
