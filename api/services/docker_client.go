package services

import (
	"bytes"
	"context"
	"fmt"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
	"github.com/docker/docker/pkg/stdcopy"

	"deeplumen-homework2-go/config"
)

func nginxExec(cmd []string) (int, string, error) {
	cfg := config.Cfg

	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return -1, "", fmt.Errorf("failed to create Docker client: %w", err)
	}
	defer cli.Close()

	ctx := context.Background()

	execID, err := cli.ContainerExecCreate(ctx, cfg.NginxContainerName, container.ExecOptions{
		Cmd:          cmd,
		AttachStdout: true,
		AttachStderr: true,
	})
	if err != nil {
		return -1, "", fmt.Errorf("failed to create exec in container '%s': %w", cfg.NginxContainerName, err)
	}

	resp, err := cli.ContainerExecAttach(ctx, execID.ID, container.ExecStartOptions{})
	if err != nil {
		return -1, "", fmt.Errorf("failed to attach to exec: %w", err)
	}
	defer resp.Close()

	var stdout, stderr bytes.Buffer
	if _, err := stdcopy.StdCopy(&stdout, &stderr, resp.Reader); err != nil {
		return -1, "", fmt.Errorf("failed to read exec output: %w", err)
	}

	inspect, err := cli.ContainerExecInspect(ctx, execID.ID)
	if err != nil {
		return -1, "", fmt.Errorf("failed to inspect exec: %w", err)
	}

	output := stdout.String() + stderr.String()
	return inspect.ExitCode, output, nil
}

// ValidateNginxConfig runs nginx -t inside the nginx container.
func ValidateNginxConfig() error {
	code, output, err := nginxExec([]string{"nginx", "-t"})
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("nginx config validation failed:\n%s", output)
	}
	return nil
}

// ReloadNginx sends a graceful reload signal to nginx.
func ReloadNginx() error {
	code, output, err := nginxExec([]string{"nginx", "-s", "reload"})
	if err != nil {
		return err
	}
	if code != 0 {
		return fmt.Errorf("nginx reload failed:\n%s", output)
	}
	return nil
}
