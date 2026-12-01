package application

import "github.com/extropy-eng/formae-plugin-kiac/ports"

type Application struct {
	reader      ports.ClusterReader
	lifecycle   ports.ClusterLifecycle
	nodePower   ports.NodePowerController
	imageLoader ports.ImageLoader
	gpuCompat   ports.GpuCompatController
	verifier    ports.ClusterVerifier
	ops         OperationRegistry
}

func New(reader ports.ClusterReader, lifecycle ports.ClusterLifecycle, nodePower ports.NodePowerController, imageLoader ports.ImageLoader, gpuCompat ports.GpuCompatController, verifier ports.ClusterVerifier) Application {
	return Application{
		reader:      reader,
		lifecycle:   lifecycle,
		nodePower:   nodePower,
		imageLoader: imageLoader,
		gpuCompat:   gpuCompat,
		verifier:    verifier,
		ops:         NewOperationRegistry(),
	}
}
