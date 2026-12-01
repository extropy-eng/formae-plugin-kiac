package domain

type TargetConfig struct {
	KiacPath             string
	ContainerPath        string
	DefaultWaitSeconds   int
	StatusTimeoutSeconds int
}
