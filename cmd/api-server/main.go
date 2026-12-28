package main

import (
	"fmt"
	"log"
	"net/http"
	"runtime/debug"
)

func main() {
	http.HandleFunc("/debug/info", handleServerInfo)
	
	fmt.Println("Starting server on :8090")
    if err := http.ListenAndServe(":8090", nil); err != nil {
		log.Fatal(err)
	}
}

func handleServerInfo(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, buildInfo.String())
}

var buildInfo *debug.BuildInfo = func() *debug.BuildInfo {
	info, _ := debug.ReadBuildInfo()
	return info
}()