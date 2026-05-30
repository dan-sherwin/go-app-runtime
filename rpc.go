package appruntime

import (
	"errors"
	"strings"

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

type rpcReceiver struct {
	runtime *runtimeState
	persist bool
}

func newRPCReceiver(runtime *runtimeState, persist bool) *rpcReceiver {
	return &rpcReceiver{runtime: runtime, persist: persist}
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

func currentStatus() (Status, error) {
	var status Status
	if err := defaultRuntime.call("Status", EmptyArgs{}, &status); err != nil {
		return Status{}, err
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
