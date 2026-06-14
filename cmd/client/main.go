package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
)

const defaultServer = "http://127.0.0.1:8080"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "price", "prices":
		runPrice(os.Args[2:])
	case "health":
		runHealth(os.Args[2:])
	default:
		printUsage()
		os.Exit(1)
	}
}

func runPrice(args []string) {
	fs := flag.NewFlagSet("price", flag.ExitOnError)
	server := fs.String("server", defaultServer, "mecx server base URL")
	_ = fs.Parse(args)

	reqURL := *server + "/api/v1/prices"

	resp, err := http.Get(reqURL)
	if err != nil {
		exitErr(err)
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func runHealth(args []string) {
	fs := flag.NewFlagSet("health", flag.ExitOnError)
	server := fs.String("server", defaultServer, "mecx server base URL")
	_ = fs.Parse(args)

	resp, err := http.Get(*server + "/health")
	if err != nil {
		exitErr(err)
	}
	defer resp.Body.Close()
	printResponse(resp)
}

func printResponse(resp *http.Response) {
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		exitErr(err)
	}

	var pretty bytes.Buffer
	if json.Indent(&pretty, body, "", "  ") == nil {
		fmt.Printf("HTTP %d\n%s\n", resp.StatusCode, pretty.String())
		return
	}
	fmt.Printf("HTTP %d\n%s\n", resp.StatusCode, string(body))
}

func printUsage() {
	fmt.Println(`Usage:
  mecx-client health [--server URL]
  mecx-client prices [--server URL]

Examples:
  mecx-client prices`)
}

func exitErr(err error) {
	fmt.Fprintln(os.Stderr, "error:", err)
	os.Exit(1)
}
