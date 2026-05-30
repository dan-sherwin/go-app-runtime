package appruntime

type Status struct {
	AppName             string
	Level               string
	Verbose             bool
	SlogDefault         bool
	DevLogBus           bool
	DevLogBusEndpoint   string
	DevLogBusSource     string
	DevLogBusGeneration uint64
	DevLogBusLastError  string
	Generation          uint64
}

type DevLogBusStatus struct {
	Enabled    bool
	Endpoint   string
	Source     string
	Generation uint64
	LastError  string
}
