package main

type StartRequest struct {
	Image string   `json:"image"`
	Name  string   `json:"name"`
	Ports []string `json:"ports"`
	Envs  []string `json:"envs"`
}

type StopRequest struct {
	Name string `json:"name"`
}
