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
	if r.URL.Query().Has("full") {
		fmt.Fprintln(w, buildInfo.String())
	} else {
		var vcsRevision, vcsTime string
		for _, settings := range buildInfo.Settings {
			switch settings.Key {
			case "vcs.revision":
				vcsRevision = settings.Value
			case "vcs.time":
				vcsTime = settings.Value
			}
		}
		fmt.Fprintln(w, "Go Version:", buildInfo.GoVersion, "Build Revision:", vcsRevision[:8], "Build Time:", vcsTime)
	}
}

var buildInfo *debug.BuildInfo = func() *debug.BuildInfo {
	info, _ := debug.ReadBuildInfo()
	return info
}()