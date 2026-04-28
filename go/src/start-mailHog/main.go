package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <start|stop> [options]")
		return
	}

	switch os.Args[1] {
	case "start":
		startContainer(os.Args[2:])
	case "stop":
		stopContainer(os.Args[2:])
	default:
		fmt.Println("Unknown command. Use 'start' or 'stop'.")
	}

}

func startContainer(args []string) {
	// Define flags for start
	fs := flag.NewFlagSet("start", flag.ExitOnError)
	name := fs.String("name", "mycontainer", "Container name")
	image := fs.String("image", "", "Docker image to run(required)")
	ports := fs.String("ports", "", "Comma-separated list of port mappings (e.g., 8080:80,8443:443)")
	envs := fs.String("env", "", "Comma-separated envs vars (e.g KEY=value, FOO=bar)")
	fs.Parse(args)

	if *image == "" {
		fmt.Println("Error: --image flag is required")
		return
	}
	// Remove existing container if it exists
	exec.Command("docker", "rm", "-f", *name).Run()

	// build docker run args
	runArgs := []string{"run", "-d", "--name", *name}

	// Add port mappings
	if *ports != "" {
		for _, port := range strings.Split(*ports, ",") {
			runArgs = append(runArgs, "-p", port)
		}
	}

	// Add environment variables
	if *envs != "" {
		for _, env := range strings.Split(*envs, ",") {
			runArgs = append(runArgs, "-e", env)
		}
	}

	// Add image to args
	runArgs = append(runArgs, *image)

	// Run the docker command
	cmd := exec.Command("docker", runArgs...)

	// Attach output from docker to terminal/console
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Run the command
	if err := cmd.Run(); err != nil {
		fmt.Printf("Failed to start container: %v\n", err)
		return
	}

	fmt.Printf("Container %s started successfully using image %s at ports %s\n", *name, *image, *ports)
}

func stopContainer(args []string) {
	// Define flags for stop
	fs := flag.NewFlagSet("stop", flag.ExitOnError)
	name := fs.String("name", "", "Container name (required)")
	fs.Parse(args)

	if *name == "" {
		fmt.Println("Error: --name is required to stop a container")
		return
	}

	// Run docker stop
	cmd := exec.Command("docker", "stop", *name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		fmt.Printf("Failed to stop container: %v\n", err)
		return
	}

	fmt.Printf("Container %s stopped successfully\n", *name)
}
