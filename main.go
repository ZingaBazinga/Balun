package main

import (
	"fmt"
	"net/http"
	"runtime/debug"
)

func main() {
	http.HandleFunc("/debug/info", handleServerInfo)
	
	fmt.Println("Starting server on :8090")
    http.ListenAndServe(":8090", nil)
}

func handleServerInfo(w http.ResponseWriter, r *http.Request) {
	bi, ok := debug.ReadBuildInfo()
	if ok {
		fmt.Fprintln(w, bi.String())
	} else {
		fmt.Fprintln(w, "Build info not available")
	}
}