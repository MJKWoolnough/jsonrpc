# jsonrpc

[![CI](https://github.com/MJKWoolnough/jsonrpc/actions/workflows/go-checks.yml/badge.svg)](https://github.com/MJKWoolnough/jsonrpc/actions)
[![Go Reference](https://pkg.go.dev/badge/vimagination.zapto.org/jsonrpc.svg)](https://pkg.go.dev/vimagination.zapto.org/jsonrpc)
[![Go Report Card](https://goreportcard.com/badge/vimagination.zapto.org/jsonrpc)](https://goreportcard.com/report/vimagination.zapto.org/jsonrpc)

--
    import "vimagination.zapto.org/jsonrpc"

Package jsonrpc implements simple JSON RPC client/server message handling systems.

## Highlights

 - JSONRPC client that can send request, or wait for server pushed messages.
 - JSONRPC server that can handle requests using a simple `Handler` interface, or push messages to the clients.
 - Works over any `io.ReadWriter`.

## Usage

```go
package main

import (
	"encoding/json"
	"fmt"
	"net"

	"vimagination.zapto.org/jsonrpc"
)


func Handler(method string, params json.RawMessage) (any, error) {
	if method == "welcome" {
		var name string

		if err := json.Unmarshal(params, &name); err != nil {
			return nil, err
		}

		return "Welcome, " + name, nil
	}

	return nil, fmt.Errorf("unknown method: %s", method)
}

func main() {
	server, client := net.Pipe()

	go jsonrpc.New(server, jsonrpc.HandlerFunc(handler)).Handle()

	var response string

	if err := jsonrpc.NewClient(client).RequestValue("welcome", "User", &response); err != nil {
		fmt.Println("Error: ", err)
	} else {
		fmt.Println(response)
	}

	// Output: Welcome, User
}
```

## Documentation

Full API docs can be found at:

https://pkg.go.dev/vimagination.zapto.org/jsonrpc
