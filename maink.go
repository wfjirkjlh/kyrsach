package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

const logFile = "log.txt"

func handler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodGet:
		data, err := os.ReadFile(logFile)
		if err != nil {
			http.Error(w, "Log file not found", http.StatusNotFound)
			return
		}
		fmt.Fprint(w, string(data))

	case http.MethodPost:
		body, _ := io.ReadAll(r.Body)
		timestamp := time.Now().Format("2006-01-02 15:04:05")
		entry := fmt.Sprintf("[%s] %s\n", timestamp, string(body))

		f, _ := os.OpenFile(logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
		defer f.Close()
		f.WriteString(entry)

		w.Write([]byte("Data added to log"))

	case http.MethodDelete:
		os.Truncate(logFile, 0)
		w.Write([]byte("Log cleared"))

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func main() {
	http.HandleFunc("/", handler)
	log.Println("Server started at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
