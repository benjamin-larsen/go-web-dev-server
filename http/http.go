package http

import (
	"fmt"
	"net"
	"net/http"
	"time"
)

var mux *http.ServeMux;
var serverSocket net.Listener;
var server http.Server;

func StartHTTP(port uint16) {
	mux = http.NewServeMux()

	server = http.Server{
		Handler: mux,
		IdleTimeout: 5 * time.Second,
	}

	serverSocket, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))

	if err != nil {
		panic(err)
	}

	// Carriage Return to clear current line, set > to next line
	fmt.Printf("\rServer is listening on port %d\n> ", port)

	err = server.Serve(serverSocket)

	if err != nil {
		panic(err)
	}
}