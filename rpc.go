package appruntime

import (
	"errors"
	"strings"

	"github.com/dan-sherwin/devlogbus/pkg/client"
	devlogruntime "github.com/dan-sherwin/devlogbus/pkg/runtime"
	app_settings "github.com/dan-sherwin/go-app-settings"
	"github.com/dan-sherwin/go-applog"
)

type EmptyArgs struct{}

type LevelArgs struct {
	Level string
}

type ConfigureArgs struct {
	Level string
}

type DevLogBusEndpointArgs struct {
	Endpoint string
}

type DevLogBusConfigureArgs struct {
	Enabled  bool
	Endpoint string
}

type rpcReceiver struct {
	runtime *runtimeState
	persist bool
}

type devLogBusRPCReceiver struct {
	runtime *runtimeState
	persist bool
}

func newRPCReceiver(runtime *runtimeState, persist bool) *rpcReceiver {
	return &rpcReceiver{runtime: runtime, persist: persist}
}

func newDevLogBusRPCReceiver(runtime *runtimeState, persist bool) *devLogBusRPCReceiver {
	return &devLogBusRPCReceiver{runtime: runtime, persist: persist}
}

func (r *rpcReceiver) Status(_ EmptyArgs, reply *Status) error {
	status, err := r.status()
	if err != nil {
		return err
	}
	*reply = status
	return nil
}

func (r *rpcReceiver) Configure(args ConfigureArgs, reply *Status) error {
	return r.SetLevel(LevelArgs{Level: args.Level}, reply)
}

func (r *rpcReceiver) SetLevel(args LevelArgs, reply *Status) error {
	if strings.TrimSpace(args.Level) == "" {
		return errors.New("log level cannot be empty")
	}
	if r.persist {
		if err := app_settings.SetSetting(applog.SettingLogLevel, args.Level); err != nil {
			return err
		}
	} else if err := applog.SetLevel(args.Level); err != nil {
		return err
	}
	return r.Status(EmptyArgs{}, reply)
}

func (r *rpcReceiver) status() (Status, error) {
	if r == nil || r.runtime == nil {
		return Status{}, errors.New("app runtime is not configured")
	}
	return r.runtime.status(), nil
}

func (r *devLogBusRPCReceiver) Status(_ EmptyArgs, reply *DevLogBusStatus) error {
	status, err := r.status()
	if err != nil {
		return err
	}
	*reply = status
	return nil
}

func (r *devLogBusRPCReceiver) Configure(args DevLogBusConfigureArgs, reply *DevLogBusStatus) error {
	if err := validateDevLogBusEndpoint(args.Endpoint); err != nil {
		return err
	}
	if r.persist {
		if args.Enabled {
			if err := app_settings.SetSetting(settingDevLogBusEndpoint, args.Endpoint); err != nil {
				return err
			}
			if err := app_settings.SetSetting(settingDevLogBusEnabled, true); err != nil {
				return err
			}
		} else {
			if err := app_settings.SetSetting(settingDevLogBusEnabled, false); err != nil {
				return err
			}
			if err := app_settings.SetSetting(settingDevLogBusEndpoint, args.Endpoint); err != nil {
				return err
			}
		}
	} else if err := r.runtime.configureDevLogBus(args); err != nil {
		return err
	}
	return r.Status(EmptyArgs{}, reply)
}

func (r *devLogBusRPCReceiver) Enable(_ EmptyArgs, reply *DevLogBusStatus) error {
	if r.persist {
		if err := app_settings.SetSetting(settingDevLogBusEnabled, true); err != nil {
			return err
		}
	} else if err := r.runtime.setDevLogBusEnabled(true); err != nil {
		return err
	}
	return r.Status(EmptyArgs{}, reply)
}

func (r *devLogBusRPCReceiver) Disable(_ EmptyArgs, reply *DevLogBusStatus) error {
	if r.persist {
		if err := app_settings.SetSetting(settingDevLogBusEnabled, false); err != nil {
			return err
		}
	} else if err := r.runtime.setDevLogBusEnabled(false); err != nil {
		return err
	}
	return r.Status(EmptyArgs{}, reply)
}

func (r *devLogBusRPCReceiver) SetEndpoint(args DevLogBusEndpointArgs, reply *DevLogBusStatus) error {
	if err := validateDevLogBusEndpoint(args.Endpoint); err != nil {
		return err
	}
	if r.persist {
		if err := app_settings.SetSetting(settingDevLogBusEndpoint, args.Endpoint); err != nil {
			return err
		}
	} else if err := r.runtime.setDevLogBusEndpoint(args.Endpoint); err != nil {
		return err
	}
	return r.Status(EmptyArgs{}, reply)
}

func (r *devLogBusRPCReceiver) status() (DevLogBusStatus, error) {
	if r == nil || r.runtime == nil {
		return DevLogBusStatus{}, errDevLogBusNotConfigured()
	}
	return r.runtime.devLogBusStatus(), nil
}

func currentStatus() (Status, error) {
	var status Status
	if err := defaultRuntime.call("Status", EmptyArgs{}, &status); err != nil {
		return Status{}, err
	}
	return status, nil
}

func currentDevLogBusStatus() (DevLogBusStatus, error) {
	var status DevLogBusStatus
	if err := defaultRuntime.callDevLogBus("Status", EmptyArgs{}, &status); err != nil {
		return DevLogBusStatus{}, err
	}
	return status, nil
}

func enableDevLogBus(endpoint string) (DevLogBusStatus, error) {
	if strings.TrimSpace(endpoint) != "" {
		return configureDevLogBus(DevLogBusConfigureArgs{Enabled: true, Endpoint: endpoint})
	}
	var status DevLogBusStatus
	if err := defaultRuntime.callDevLogBus("Enable", EmptyArgs{}, &status); err != nil {
		return DevLogBusStatus{}, err
	}
	return status, nil
}

func disableDevLogBus() (DevLogBusStatus, error) {
	var status DevLogBusStatus
	if err := defaultRuntime.callDevLogBus("Disable", EmptyArgs{}, &status); err != nil {
		return DevLogBusStatus{}, err
	}
	return status, nil
}

func setDevLogBusEndpoint(endpoint string) (DevLogBusStatus, error) {
	var status DevLogBusStatus
	if err := defaultRuntime.callDevLogBus("SetEndpoint", DevLogBusEndpointArgs{Endpoint: endpoint}, &status); err != nil {
		return DevLogBusStatus{}, err
	}
	return status, nil
}

func configureDevLogBus(config DevLogBusConfigureArgs) (DevLogBusStatus, error) {
	var status DevLogBusStatus
	if err := defaultRuntime.callDevLogBus("Configure", config, &status); err != nil {
		return DevLogBusStatus{}, err
	}
	return status, nil
}

func setRuntimeLevel(level string) (Status, error) {
	var status Status
	if err := defaultRuntime.call("SetLevel", LevelArgs{Level: level}, &status); err != nil {
		return Status{}, err
	}
	return status, nil
}

func (s *runtimeState) call(method string, args any, reply any) error {
	s.mu.RLock()
	callRPC := s.callRPC
	rpcName := s.rpcName
	s.mu.RUnlock()
	if callRPC == nil {
		return errors.New("app runtime RPC caller is not configured")
	}
	if strings.TrimSpace(rpcName) == "" {
		rpcName = defaultLoggingRPCName
	}
	return callRPC(rpcName+"."+method, args, reply)
}

func (s *runtimeState) callDevLogBus(method string, args any, reply any) error {
	s.mu.RLock()
	callRPC := s.callRPC
	rpcName := s.devLogBusRPCName
	s.mu.RUnlock()
	if callRPC == nil {
		return errors.New("devlogbus RPC caller is not configured")
	}
	if strings.TrimSpace(rpcName) == "" {
		rpcName = defaultDevLogBusRPCName
	}
	return callRPC(rpcName+"."+method, args, reply)
}

func fromDevLogBusStatus(status devlogruntime.Status) DevLogBusStatus {
	return DevLogBusStatus{
		Enabled:    status.Enabled,
		Endpoint:   status.Endpoint,
		Source:     status.Source,
		Generation: status.Generation,
		LastError:  status.LastError,
	}
}

func errDevLogBusNotConfigured() error {
	return errors.New("devlogbus runtime is not configured")
}

func validateDevLogBusEndpoint(endpoint string) error {
	endpoint = strings.TrimSpace(endpoint)
	if endpoint == "" {
		return nil
	}
	_, err := client.ParseEndpoint(endpoint)
	return err
}
