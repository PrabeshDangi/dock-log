package main

import (
	"context"
	"fmt"
	"os"

	"dock-log/application"
	"dock-log/infrastructure"
	"dock-log/presentation"

	"github.com/docker/docker/client"
)

func main() {
	// Initialize Docker client
	dockerClient, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error connecting to Docker: %v\n", err)
		os.Exit(1)
	}
	defer dockerClient.Close()

	// Verify Docker connection
	ctx := context.Background()
	_, err = dockerClient.Ping(ctx)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: Cannot connect to Docker daemon. Make sure Docker is running.\n")
		os.Exit(1)
	}

	// Initialize infrastructure layer (repositories)
	containerRepo := infrastructure.NewDockerContainerRepository(dockerClient)
	imageRepo := infrastructure.NewDockerImageRepository(dockerClient)
	volumeRepo := infrastructure.NewDockerVolumeRepository(dockerClient)

	// Initialize application layer (services)
	containerService := application.NewContainerService(containerRepo)
	imageService := application.NewImageService(imageRepo)
	volumeService := application.NewVolumeService(volumeRepo)

	// Initialize presentation layer
	app := presentation.NewApp(containerService, imageService, volumeService)

	// Run the application
	if err := app.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}