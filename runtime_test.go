package appruntime

import (
	"strings"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/dan-sherwin/go-applog"
)

func TestConfigureKongVars(t *testing.T) {
	resetForTest()
	if err := SetLevel(applog.LevelDebug3); err != nil {
		t.Fatal(err)
	}
	var vars kong.Vars
	ConfigureKongVars(&vars)

	if vars[KongLoggingLevelVar] != applog.LevelDebug3 {
		t.Fatalf("logging level var = %q, want %q", vars[KongLoggingLevelVar], applog.LevelDebug3)
	}
	if vars[applog.SettingLogLevel] != applog.LevelDebug3 {
		t.Fatalf("log level setting var = %q, want %q", vars[applog.SettingLogLevel], applog.LevelDebug3)
	}
}

func TestSetupRegistersLoggingRPC(t *testing.T) {
	resetForTest()
	receivers := map[string]any{}
	Setup(SetupOptions{
		AppName:               "runtime-test",
		DisableDevLogBus:      true,
		DisableRPCPersistence: true,
		DisableSlogDefault:    true,
		RegisterRPC: func(name string, receiver any) {
			receivers[name] = receiver
		},
	})

	receiver, ok := receivers[defaultLoggingRPCName].(interface {
		SetLevel(LevelArgs, *Status) error
	})
	if !ok {
		t.Fatalf("logging RPC receiver was not registered: %#v", receivers)
	}
	if _, ok := receivers[defaultDevLogBusRPCName]; ok {
		t.Fatalf("devlogbus RPC receiver was registered while DevLogBus was disabled")
	}

	var status Status
	if err := receiver.SetLevel(LevelArgs{Level: applog.LevelDebug4}, &status); err != nil {
		t.Fatal(err)
	}
	if status.Level != applog.LevelDebug4 {
		t.Fatalf("status level = %q, want %q", status.Level, applog.LevelDebug4)
	}
	if status.DevLogBus {
		t.Fatalf("devlogbus status = true, want false")
	}
}

func TestSetupRegistersDevLogBusRPC(t *testing.T) {
	resetForTest()
	receivers := map[string]any{}
	Setup(SetupOptions{
		AppName:               "runtime-test",
		DisableRPCPersistence: true,
		DisableSlogDefault:    true,
		RegisterRPC: func(name string, receiver any) {
			receivers[name] = receiver
		},
	})

	receiver, ok := receivers[defaultDevLogBusRPCName].(interface {
		Enable(EmptyArgs, *DevLogBusStatus) error
		Disable(EmptyArgs, *DevLogBusStatus) error
		SetEndpoint(DevLogBusEndpointArgs, *DevLogBusStatus) error
	})
	if !ok {
		t.Fatalf("devlogbus RPC receiver was not registered: %#v", receivers)
	}

	var status DevLogBusStatus
	if err := receiver.SetEndpoint(DevLogBusEndpointArgs{Endpoint: "127.0.0.1:7422"}, &status); err != nil {
		t.Fatal(err)
	}
	if status.Endpoint != "127.0.0.1:7422" {
		t.Fatalf("endpoint = %q, want 127.0.0.1:7422", status.Endpoint)
	}
	if err := receiver.Disable(EmptyArgs{}, &status); err != nil {
		t.Fatal(err)
	}
	if status.Enabled {
		t.Fatalf("enabled = true, want false")
	}
	if err := receiver.Enable(EmptyArgs{}, &status); err != nil {
		t.Fatal(err)
	}
	if !status.Enabled {
		t.Fatalf("enabled = false, want true")
	}
}

func TestDevLogBusCommandUsesConfiguredRPC(t *testing.T) {
	resetForTest()
	Setup(SetupOptions{
		AppName:               "runtime-test",
		DisableRPCPersistence: true,
		DisableSlogDefault:    true,
		CallRPC: func(serviceMethod string, args any, reply any) error {
			if serviceMethod != defaultDevLogBusRPCName+".Configure" {
				t.Fatalf("service method = %q", serviceMethod)
			}
			config := args.(DevLogBusConfigureArgs)
			if !config.Enabled {
				t.Fatalf("configure enabled = false, want true")
			}
			if config.Endpoint != "127.0.0.1:7422" {
				t.Fatalf("configure endpoint = %q", config.Endpoint)
			}
			statusReply := reply.(*DevLogBusStatus)
			statusReply.Enabled = config.Enabled
			statusReply.Endpoint = config.Endpoint
			statusReply.Source = "runtime-test"
			return nil
		},
	})

	status, err := enableDevLogBus("127.0.0.1:7422")
	if err != nil {
		t.Fatal(err)
	}
	if !status.Enabled {
		t.Fatalf("enabled = false, want true")
	}
	if status.Endpoint != "127.0.0.1:7422" {
		t.Fatalf("endpoint = %q, want 127.0.0.1:7422", status.Endpoint)
	}
}

func TestLoggingCommandUsesConfiguredRPC(t *testing.T) {
	resetForTest()
	Setup(SetupOptions{
		AppName:               "runtime-test",
		DisableDevLogBus:      true,
		DisableRPCPersistence: true,
		DisableSlogDefault:    true,
		CallRPC: func(serviceMethod string, args any, reply any) error {
			if serviceMethod != defaultLoggingRPCName+".SetLevel" {
				t.Fatalf("service method = %q", serviceMethod)
			}
			statusReply := reply.(*Status)
			statusReply.AppName = "runtime-test"
			statusReply.Level = args.(LevelArgs).Level
			return nil
		},
	})

	status, err := setRuntimeLevel(applog.LevelWarn)
	if err != nil {
		t.Fatal(err)
	}
	if status.Level != applog.LevelWarn {
		t.Fatalf("status level = %q, want %q", status.Level, applog.LevelWarn)
	}
}

func resetForTest() {
	if defaultRuntime != nil {
		defaultRuntime.close()
	}
	defaultRuntime = newRuntimeState()
	if err := applog.SetLevel(applog.LevelInfo); err != nil {
		panic(err)
	}
	applog.Setup(applog.SetupOptions{
		AppName:            "test",
		DisableSlogDefault: true,
	})
}

func TestSetLevelRejectsEmptyLevel(t *testing.T) {
	resetForTest()
	receiver := newRPCReceiver(defaultRuntime, false)
	var status Status
	err := receiver.SetLevel(LevelArgs{}, &status)
	if err == nil || !strings.Contains(err.Error(), "log level cannot be empty") {
		t.Fatalf("expected empty level error, got %v", err)
	}
}
