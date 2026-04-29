package main

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/gofiber/fiber/v2"
)

// registerRoutes sets up all API endpoints
func registerRoutes(app *fiber.App) {
	app.Post("/start", startHandler)
	app.Post("/stop", stopHandler)
}

func startHandler(c *fiber.Ctx) error {
	var req StartRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Image == "" || req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Image and Name are required"})
	}

	// Remove existing container if it exists
	exec.Command("docker", "rm", "-f", req.Name).Run()

	// build docker run args
	args := []string{"run", "-d", "--name", req.Name}
	for _, port := range req.Ports {
		args = append(args, "-p", port)
	}
	for _, env := range req.Envs {
		args = append(args, "-e", env)
	}
	args = append(args, req.Image)

	// Run the docker command
	cmd := exec.Command("docker", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Failed to start container: %v", err)})
	}

	return c.JSON(fiber.Map{"message": fmt.Sprintf("Container %s started successfully using image %s at ports %v", req.Name, req.Image, req.Ports)})
}

func stopHandler(c *fiber.Ctx) error {
	var req StopRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid request body"})
	}

	if req.Name == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Name is required"})
	}

	cmd := exec.Command("docker", "stop", req.Name)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": fmt.Sprintf("Failed to stop container: %v", err)})
	}

	return c.JSON(fiber.Map{"message": fmt.Sprintf("Container %s stopped successfully", req.Name)})
}
