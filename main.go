package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"

	"github.com/benjamin-larsen/go-web-dev-server/http"
)

func main() {
	//var x uint = 131073

	portUint := flag.Uint("port", 3000, "Port Number for Development Server")

	flag.Parse()

	if *portUint > 65535 {
		panic("--port flag can't have a value greater than 65535")
	}

	go http.StartHTTP(uint16(*portUint))

	scanner := bufio.NewScanner(os.Stdin)

	for {
        fmt.Print("> ")

        if !scanner.Scan() {
            break
        }

		cmd := scanner.Text();

		switch cmd {
			case "reload disable": {
				if (!http.IsReloadEnabled()) {
					fmt.Println("Live Reload is already disabled.")
				} else {
					fmt.Println("Live Reload has been disabled.")
					http.SetReloadEnabled(false)
				}
			}

			case "reload enable": {
				if (http.IsReloadEnabled()) {
					fmt.Println("Live Reload is already enabled.")
				} else {
					fmt.Println("Live Reload has been enabled.")
					http.SetReloadEnabled(true)
				}
			}

			case "reload status": {
				if (http.IsReloadEnabled()) {
					fmt.Println("Live Reload is enabled.")
				} else {
					fmt.Println("Live Reload is disabled.")
				}
			}

			default: {
				fmt.Printf("Unknown command: %s\n", cmd)
			}
		}
    }

	fmt.Println("\nProgram Exited.")
}