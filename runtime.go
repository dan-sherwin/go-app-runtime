package appruntime

import (
	"io"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/dan-sherwin/go-applog"
	godevlogbus "github.com/dan-sherwin/go-devlogbus"
)

const defaultLoggingRPCName = "AppLog"

type RegisterRPCFunc = godevlogbus.RegisterRPCFunc
type CallRPCFunc = godevlogbus.CallRPCFunc

type SetupOptions struct {
	AppName               string
	Version               string
	Commit                string
	BuildDate             string
	Verbose               bool
	Output                io.Writer
	DisableSlogDefault    bool
	Handlers              []slog.Handler
	DisableDevLogBus      bool
	RPCName               string
	DevLogBusRPCName      string
	RegisterRPC           RegisterRPCFunc
	CallRPC               CallRPCFunc
	QueueSize             int
	PublishTimeout        time.Duration
	DisableRPCPersistence bool
}

type runtimeState struct {
	mu                 sync.RWMutex
	appName            string
	output             io.Writer
	disableDevLogBus   bool
	rpcName            string
	callRPC            CallRPCFunc
	settingsRegistered bool
	rpcRegistered      bool
	devLogBusSetup     bool
}

var defaultRuntime = newRuntimeState()

func newRuntimeState() *runtimeState {
	return &runtimeState{
		appName: "unknown",
		output:  os.Stdout,
		rpcName: defaultLoggingRPCName,
	}
}

func Setup(options SetupOptions) {
	defaultRuntime.setup(options)
}

func SetVerbose(verbose bool) {
	applog.SetVerbose(verbose)
}

func SetLevel(value string) error {
	return applog.SetLevel(value)
}

func Level() string {
	return applog.Level()
}

func RuntimeStatus() Status {
	return defaultRuntime.status()
}

func (s *runtimeState) setup(options SetupOptions) {
	appName := strings.TrimSpace(options.AppName)
	if appName == "" {
		appName = "unknown"
	}
	output := options.Output
	if output == nil {
		output = os.Stdout
	}
	rpcName := strings.TrimSpace(options.RPCName)
	if rpcName == "" {
		rpcName = defaultLoggingRPCName
	}

	s.mu.Lock()
	s.appName = appName
	s.output = output
	s.disableDevLogBus = options.DisableDevLogBus
	s.rpcName = rpcName
	s.callRPC = options.CallRPC
	registerSettings := !s.settingsRegistered
	if registerSettings {
		s.settingsRegistered = true
	}
	registerRPC := options.RegisterRPC != nil && !s.rpcRegistered
	if registerRPC {
		s.rpcRegistered = true
	}
	setupDevLogBus := !options.DisableDevLogBus && !s.devLogBusSetup
	if setupDevLogBus {
		s.devLogBusSetup = true
	}
	s.mu.Unlock()

	if registerSettings {
		registerSettingsHandlers()
	}
	if setupDevLogBus {
		godevlogbus.Setup(godevlogbus.SetupOptions{
			Source:                appName,
			RPCName:               options.DevLogBusRPCName,
			RegisterRPC:           options.RegisterRPC,
			CallRPC:               options.CallRPC,
			Output:                output,
			QueueSize:             options.QueueSize,
			PublishTimeout:        options.PublishTimeout,
			DisableRPCPersistence: options.DisableRPCPersistence,
		})
	}
	if registerRPC {
		options.RegisterRPC(rpcName, newRPCReceiver(s, !options.DisableRPCPersistence))
	}

	handlers := append([]slog.Handler(nil), options.Handlers...)
	if !options.DisableDevLogBus {
		handlers = godevlogbus.WithHandler(handlers, slog.LevelDebug)
	}
	applog.Setup(applog.SetupOptions{
		AppName:            appName,
		Version:            options.Version,
		Commit:             options.Commit,
		BuildDate:          options.BuildDate,
		Verbose:            options.Verbose,
		Output:             output,
		DisableSlogDefault: options.DisableSlogDefault,
		Handlers:           handlers,
	})
}

func (s *runtimeState) status() Status {
	appStatus := applog.RuntimeStatus()
	s.mu.RLock()
	devLogBus := !s.disableDevLogBus
	s.mu.RUnlock()

	return Status{
		AppName:     appStatus.AppName,
		Level:       appStatus.Level,
		Verbose:     appStatus.Verbose,
		SlogDefault: appStatus.SlogDefault,
		DevLogBus:   devLogBus,
		Generation:  appStatus.Generation,
	}
}

func runtimeWriter() io.Writer {
	defaultRuntime.mu.RLock()
	defer defaultRuntime.mu.RUnlock()
	if defaultRuntime.output == nil {
		return os.Stdout
	}
	return defaultRuntime.output
}
