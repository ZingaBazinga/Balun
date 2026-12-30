package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
)


type servicesState struct {
	name string
	unknown bool
	err string
	meta string
}

func (s servicesState) Commit() string {
	n := strings.Index(s.meta, "Build Version: ")
	if n == -1 {
		return ""
	}

	commite, _, _ := strings.Cut(s.meta[n + len("Build Version: "):], " ")
	return commite
}

func fetchServiceState(ctx context.Context, serviceName string) servicesState {
	serviceState := servicesState{name: serviceName}
	port, ok := servicePorts[serviceName]
	if !ok {
		serviceState.unknown = true
		return  serviceState
	}

	url := fmt.Sprintf("http://localhost:%d/debug/info", port)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		serviceState.err = fmt.Sprintf("building requesr: %v", err)
		return serviceState
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		serviceState.err = fmt.Sprintf("get service info: %v", err)
		return serviceState
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		serviceState.err = fmt.Sprintf("retuened, non-ok status code: %d", resp.StatusCode)
		return serviceState
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		serviceState.err = fmt.Sprintf("read response body: %v", err)
		return serviceState
	}
	serviceState.meta = string(body)
	return serviceState
}
