package main

import (
	"bufio"
	//"net/http"
	"fmt"
	"os"
)

var reloadEnabled bool = true;

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	for {
        fmt.Print("> ")

        if !scanner.Scan() {
            break
        }

		cmd := scanner.Text();

		switch cmd {
			case "reload disable": {
				if (!reloadEnabled) {
					fmt.Println("Live Reload is already disabled.")
				} else {
					fmt.Println("Live Reload has been disabled.")
					reloadEnabled = false;
				}
			}

			case "reload enable": {
				if (reloadEnabled) {
					fmt.Println("Live Reload is already enabled.")
				} else {
					fmt.Println("Live Reload has been enabled.")
					reloadEnabled = true;
				}
			}

			case "reload status": {
				if (reloadEnabled) {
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