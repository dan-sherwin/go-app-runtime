# GoAppRuntime

Generic runtime integration for Dan's Go app templates.

`appruntime` is the template-facing glue layer that combines:

- `go-applog` logging setup
- `log_level` registration through `go-app-settings`
- Kong vars for logging defaults
- runtime logging RPC commands
- DevLogBus handler, settings, RPC, and commands backed by the public DevLogBus runtime controls

The logging core stays in `github.com/dan-sherwin/go-applog`; this module owns
the app template behavior that services and CLIs can opt into.

## Service Usage

```go
appruntime.Setup(appruntime.SetupOptions{
	AppName:     consts.APPNAME,
	Version:     consts.Version,
	Commit:      consts.Commit,
	BuildDate:   consts.BuildDate,
	RegisterRPC: rpc.RegisterName,
	CallRPC:     rpc.Call,
})
```

After `app_settings.Setup` loads saved settings and before Kong parses the CLI,
refresh logging vars:

```go
appruntime.ConfigureKongVars(&vars)
```

Embed the runtime commands in the Kong command tree:

```go
type Commands struct {
	appruntime.CommandDef
}
```

That exposes:

```text
service logging status
service logging level debug3
service devlogbus status
service devlogbus enable
service devlogbus disable
service devlogbus setEndpoint /tmp/devlogbus/devlogbus.sock
```

## CLI Usage

CLIs that use `app_settings` can call `Setup` with DevLogBus disabled:

```go
appruntime.Setup(appruntime.SetupOptions{
	AppName:          consts.APPNAME,
	Version:          consts.Version,
	Commit:           consts.Commit,
	BuildDate:        consts.BuildDate,
	Output:           os.Stderr,
	Verbose:          true,
	DisableDevLogBus: true,
})
```

CLIs without settings can use `go-applog` directly.
