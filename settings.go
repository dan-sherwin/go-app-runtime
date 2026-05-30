package appruntime

import (
	"github.com/alecthomas/kong"
	app_settings "github.com/dan-sherwin/go-app-settings"
	"github.com/dan-sherwin/go-applog"
)

const KongLoggingLevelVar = "logging_level"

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
