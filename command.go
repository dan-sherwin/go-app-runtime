package appruntime

import (
	"fmt"
	"io"
)

type CommandDef struct {
	Logging   Commands         `cmd:"" name:"logging" help:"Manage runtime application logging" group:"Logging"`
	DevLogBus devLogBusCommand `cmd:"" name:"devlogbus" help:"Manage runtime DevLogBus logging" group:"Logging"`
}

type Commands struct {
	Status statusCommand `cmd:"" help:"Show runtime application logging status" default:"1"`
	Level  levelCommand  `cmd:"" help:"Set runtime application log level"`
}

type statusCommand struct{}

type levelCommand struct {
	Level string `arg:"" enum:"error,warn,info,debug,debug2,debug3,debug4,debug5" help:"error, warn, info, debug, debug2, debug3, debug4, or debug5" required:""`
}

type devLogBusCommand struct {
	Status      devLogBusStatusCommand      `cmd:"" help:"Show runtime DevLogBus status" default:"1"`
	Enable      devLogBusEnableCommand      `cmd:"" help:"Enable runtime DevLogBus publishing"`
	Disable     devLogBusDisableCommand     `cmd:"" help:"Disable runtime DevLogBus publishing"`
	SetEndpoint devLogBusSetEndpointCommand `cmd:"" name:"setEndpoint" help:"Set the runtime DevLogBus endpoint"`
}

type devLogBusStatusCommand struct{}

type devLogBusEnableCommand struct {
	Endpoint string `help:"Optional endpoint to set before enabling"`
}

type devLogBusDisableCommand struct{}

type devLogBusSetEndpointCommand struct {
	Endpoint string `arg:"" help:"Unix socket path, unix:/path.sock, tcp://host:port, or host:port" required:""`
}

func (c *statusCommand) Run() error {
	status, err := currentStatus()
	if err != nil {
		status = RuntimeStatus()
	}
	printLoggingStatus(runtimeWriter(), status)
	return err
}

func (c *levelCommand) Run() error {
	status, err := setRuntimeLevel(c.Level)
	if err != nil {
		return err
	}
	printLoggingStatus(runtimeWriter(), status)
	return nil
}

func (c *devLogBusStatusCommand) Run() error {
	status, err := currentDevLogBusStatus()
	if err != nil {
		return err
	}
	printDevLogBusStatus(runtimeWriter(), status)
	return nil
}

func (c *devLogBusEnableCommand) Run() error {
	status, err := enableDevLogBus(c.Endpoint)
	if err != nil {
		return err
	}
	printDevLogBusStatus(runtimeWriter(), status)
	return nil
}

func (c *devLogBusDisableCommand) Run() error {
	status, err := disableDevLogBus()
	if err != nil {
		return err
	}
	printDevLogBusStatus(runtimeWriter(), status)
	return nil
}

func (c *devLogBusSetEndpointCommand) Run() error {
	status, err := setDevLogBusEndpoint(c.Endpoint)
	if err != nil {
		return err
	}
	printDevLogBusStatus(runtimeWriter(), status)
	return nil
}

func printLoggingStatus(writer io.Writer, status Status) {
	if writer == nil {
		writer = io.Discard
	}
	fmt.Fprintf(writer, "App:            %s\n", status.AppName)
	fmt.Fprintf(writer, "Level:          %s\n", status.Level)
	fmt.Fprintf(writer, "Verbose Stdout: %t\n", status.Verbose)
	fmt.Fprintf(writer, "slog Default:   %t\n", status.SlogDefault)
	fmt.Fprintf(writer, "DevLogBus:      %t\n", status.DevLogBus)
	if status.DevLogBusEndpoint != "" {
		fmt.Fprintf(writer, "DLB Endpoint:   %s\n", status.DevLogBusEndpoint)
	}
	fmt.Fprintf(writer, "Generation:     %d\n", status.Generation)
}

func printDevLogBusStatus(writer io.Writer, status DevLogBusStatus) {
	if writer == nil {
		writer = io.Discard
	}
	fmt.Fprintf(writer, "Enabled:    %t\n", status.Enabled)
	fmt.Fprintf(writer, "Endpoint:   %s\n", status.Endpoint)
	fmt.Fprintf(writer, "Source:     %s\n", status.Source)
	fmt.Fprintf(writer, "Generation: %d\n", status.Generation)
	if status.LastError != "" {
		fmt.Fprintf(writer, "Last Error: %s\n", status.LastError)
	}
}
