package appruntime

import (
	"strconv"

	"github.com/alecthomas/kong"
	app_settings "github.com/dan-sherwin/go-app-settings"
	"github.com/dan-sherwin/go-applog"
)

const (
	KongLoggingLevelVar      = "logging_level"
	settingDevLogBusEnabled  = "devlogbus_enabled"
	settingDevLogBusEndpoint = "devlogbus_endpoint"
)

func ConfigureKongVars(vars *kong.Vars) {
	if vars == nil {
		return
	}
	if *vars == nil {
		*vars = kong.Vars{}
	}
	(*vars)[KongLoggingLevelVar] = applog.Level()
	(*vars)[applog.SettingLogLevel] = applog.Level()
}

func registerSettingsHandlers() {
	app_settings.RegisterSetting(&app_settings.Setting{
		Name:        applog.SettingLogLevel,
		Description: "Logging level (error|warn|info|debug|debug2|debug3|debug4|debug5)",
		GetFunc:     applog.Level,
		SetFunc:     applog.SetLevel,
	})
}

func registerDevLogBusSettingsHandlers() {
	app_settings.RegisterSetting(&app_settings.Setting{
		Name:        settingDevLogBusEnabled,
		Description: "Publish logs to DevLogBus",
		GetFunc: func() string {
			return strconv.FormatBool(defaultRuntime.devLogBusStatus().Enabled)
		},
		SetFunc: func(value string) error {
			enabled, err := strconv.ParseBool(value)
			if err != nil {
				return err
			}
			return defaultRuntime.setDevLogBusEnabled(enabled)
		},
	})
	app_settings.RegisterSetting(&app_settings.Setting{
		Name:        settingDevLogBusEndpoint,
		Description: "DevLogBus endpoint; accepts a Unix socket path, unix:/path.sock, tcp://host:port, or host:port",
		GetFunc: func() string {
			return defaultRuntime.devLogBusStatus().Endpoint
		},
		SetFunc: func(value string) error {
			return defaultRuntime.setDevLogBusEndpoint(value)
		},
	})
}
