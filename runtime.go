package appruntime

import (
	"io"
	"log/slog"
	"os"
	goruntime "runtime"
	"strings"
	"sync"
	"time"

	"github.com/dan-sherwin/devlogbus/pkg/client"
	devlogruntime "github.com/dan-sherwin/devlogbus/pkg/runtime"
	"github.com/dan-sherwin/go-applog"
)

const (
	defaultLoggingRPCName   = "AppLog"
	defaultDevLogBusRPCName = "DevLogBus"
)

type RegisterRPCFunc func(name string, receiver any)
type CallRPCFunc func(serviceMethod string, args any, reply any) error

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
	mu                          sync.RWMutex
	appName                     string
	output                      io.Writer
	disableDevLogBus            bool
	rpcName                     string
	devLogBusRPCName            string
	callRPC                     CallRPCFunc
	settingsRegistered          bool
	devLogBusSettingsRegistered bool
	rpcRegistered               bool
	devLogBusRPCRegistered      bool
	devLogBusSetup              bool
	devLogBus                   *devlogruntime.Runtime
}

var defaultRuntime = newRuntimeState()

func newRuntimeState() *runtimeState {
	return &runtimeState{
		appName:          "unknown",
		output:           os.Stdout,
		rpcName:          defaultLoggingRPCName,
		devLogBusRPCName: defaultDevLogBusRPCName,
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
	devLogBusRPCName := strings.TrimSpace(options.DevLogBusRPCName)
	if devLogBusRPCName == "" {
		devLogBusRPCName = defaultDevLogBusRPCName
	}

	s.mu.Lock()
	s.appName = appName
	s.output = output
	s.disableDevLogBus = options.DisableDevLogBus
	s.rpcName = rpcName
	s.devLogBusRPCName = devLogBusRPCName
	s.callRPC = options.CallRPC
	registerSettings := !s.settingsRegistered
	if registerSettings {
		s.settingsRegistered = true
	}
	registerDevLogBusSettings := !options.DisableDevLogBus && !s.devLogBusSettingsRegistered
	if registerDevLogBusSettings {
		s.devLogBusSettingsRegistered = true
	}
	registerRPC := options.RegisterRPC != nil && !s.rpcRegistered
	if registerRPC {
		s.rpcRegistered = true
	}
	registerDevLogBusRPC := !options.DisableDevLogBus && options.RegisterRPC != nil && !s.devLogBusRPCRegistered
	if registerDevLogBusRPC {
		s.devLogBusRPCRegistered = true
	}
	setupDevLogBus := !options.DisableDevLogBus && !s.devLogBusSetup
	if setupDevLogBus {
		s.devLogBusSetup = true
		s.devLogBus = devlogruntime.New(devlogruntime.Options{
			Enabled:        defaultDevLogBusEnabled(),
			Endpoint:       defaultDevLogBusEndpoint(),
			Source:         appName,
			Level:          slog.LevelDebug,
			QueueSize:      options.QueueSize,
			PublishTimeout: options.PublishTimeout,
		})
	}
	devLogBus := s.devLogBus
	s.mu.Unlock()

	if registerSettings {
		registerSettingsHandlers()
	}
	if registerDevLogBusSettings {
		registerDevLogBusSettingsHandlers()
	}
	if registerRPC {
		options.RegisterRPC(rpcName, newRPCReceiver(s, !options.DisableRPCPersistence))
	}
	if registerDevLogBusRPC {
		options.RegisterRPC(devLogBusRPCName, newDevLogBusRPCReceiver(s, !options.DisableRPCPersistence))
	}

	handlers := append([]slog.Handler(nil), options.Handlers...)
	if !options.DisableDevLogBus && devLogBus != nil {
		handlers = append(handlers, devLogBus.Handler())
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
	devLogBusConfigured := !s.disableDevLogBus && s.devLogBus != nil
	devLogBusStatus := DevLogBusStatus{}
	if s.devLogBus != nil {
		devLogBusStatus = fromDevLogBusStatus(s.devLogBus.Status())
	}
	s.mu.RUnlock()

	return Status{
		AppName:             appStatus.AppName,
		Level:               appStatus.Level,
		Verbose:             appStatus.Verbose,
		SlogDefault:         appStatus.SlogDefault,
		DevLogBus:           devLogBusConfigured && devLogBusStatus.Enabled,
		DevLogBusEndpoint:   devLogBusStatus.Endpoint,
		DevLogBusSource:     devLogBusStatus.Source,
		DevLogBusGeneration: devLogBusStatus.Generation,
		DevLogBusLastError:  devLogBusStatus.LastError,
		Generation:          appStatus.Generation,
	}
}

func (s *runtimeState) devLogBusStatus() DevLogBusStatus {
	s.mu.RLock()
	devLogBus := s.devLogBus
	s.mu.RUnlock()
	if devLogBus == nil {
		return DevLogBusStatus{
			Enabled:  false,
			Endpoint: defaultDevLogBusEndpoint(),
			Source:   "unknown",
		}
	}
	return fromDevLogBusStatus(devLogBus.Status())
}

func (s *runtimeState) configureDevLogBus(config DevLogBusConfigureArgs) error {
	s.mu.RLock()
	devLogBus := s.devLogBus
	s.mu.RUnlock()
	if devLogBus == nil {
		return errDevLogBusNotConfigured()
	}
	return devLogBus.Configure(devlogruntime.Config{
		Enabled:  config.Enabled,
		Endpoint: config.Endpoint,
	})
}

func (s *runtimeState) setDevLogBusEnabled(enabled bool) error {
	s.mu.RLock()
	devLogBus := s.devLogBus
	s.mu.RUnlock()
	if devLogBus == nil {
		return errDevLogBusNotConfigured()
	}
	if enabled {
		devLogBus.Enable()
	} else {
		devLogBus.Disable()
	}
	return nil
}

func (s *runtimeState) setDevLogBusEndpoint(endpoint string) error {
	s.mu.RLock()
	devLogBus := s.devLogBus
	s.mu.RUnlock()
	if devLogBus == nil {
		return errDevLogBusNotConfigured()
	}
	return devLogBus.SetEndpoint(endpoint)
}

func (s *runtimeState) close() {
	s.mu.Lock()
	devLogBus := s.devLogBus
	s.devLogBus = nil
	s.mu.Unlock()
	if devLogBus != nil {
		_ = devLogBus.Close()
	}
}

func defaultDevLogBusEnabled() bool {
	return goruntime.GOOS == "darwin"
}

func defaultDevLogBusEndpoint() string {
	return client.DefaultSocketPath()
}

func runtimeWriter() io.Writer {
	defaultRuntime.mu.RLock()
	defer defaultRuntime.mu.RUnlock()
	if defaultRuntime.output == nil {
		return os.Stdout
	}
	return defaultRuntime.output
}
