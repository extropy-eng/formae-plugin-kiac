package domain

import "slices"

func MakeNodePowerRunning() NodePower {
	return NodePower{Tag: NodePowerRunning}
}

func MakeNodePowerStopped() NodePower {
	return NodePower{Tag: NodePowerStopped}
}

type MountSpec struct {
	Source   string
	Target   string
	Readonly bool
}

type PortMappingSpec struct {
	HostIp        string
	HostPort      int
	ContainerPort int
	Protocol      string
}

type RegistryCASpec struct {
	Authority string
	PemFile   string
}

type NodeSpec struct {
	Id          string
	ClusterName string
	Name        string
	State       string
}

type Node struct {
	Name    string
	State   string
	Ip      string
	Image   string
	Created string
}

type Cluster struct {
	Name         string
	Status       string
	RunningNodes int
	TotalNodes   int
	K8sVersion   string
	Created      string
	Nodes        []Node
}

func (c Cluster) Equals(other Cluster) bool {
	return c.Name == other.Name && c.Status == other.Status && c.RunningNodes == other.RunningNodes && c.TotalNodes == other.TotalNodes && c.K8sVersion == other.K8sVersion && c.Created == other.Created && slices.Equal(c.Nodes, other.Nodes)
}

type ClusterSpec struct {
	Name                string
	Distro              string
	Cni                 string
	Workers             int
	Cpus                string
	Memory              string
	CpMemory            string
	K8sVersion          string
	Image               string
	Kernel              string
	IpFamily            string
	Virtualization      bool
	RegistryCas         []RegistryCASpec
	K3sControlplaneArgs []string
	K3sWorkerArgs       []string
	Observability       bool
	GpuWorkers          int
	GpuImage            string
	GpuDiskSize         string
	GpuResourceDriver   string
	Gateway             bool
	NoEdgeProxy         bool
	NoLb                bool
	NoMetrics           bool
	NoStorage           bool
	Wait                string
	Dns                 []string
	Mounts              []MountSpec
	Publish             []PortMappingSpec
}

func (c ClusterSpec) Equals(other ClusterSpec) bool {
	return c.Name == other.Name && c.Distro == other.Distro && c.Cni == other.Cni && c.Workers == other.Workers && c.Cpus == other.Cpus && c.Memory == other.Memory && c.CpMemory == other.CpMemory && c.K8sVersion == other.K8sVersion && c.Image == other.Image && c.Kernel == other.Kernel && c.IpFamily == other.IpFamily && c.Virtualization == other.Virtualization && slices.Equal(c.RegistryCas, other.RegistryCas) && slices.Equal(c.K3sControlplaneArgs, other.K3sControlplaneArgs) && slices.Equal(c.K3sWorkerArgs, other.K3sWorkerArgs) && c.Observability == other.Observability && c.GpuWorkers == other.GpuWorkers && c.GpuImage == other.GpuImage && c.GpuDiskSize == other.GpuDiskSize && c.GpuResourceDriver == other.GpuResourceDriver && c.Gateway == other.Gateway && c.NoEdgeProxy == other.NoEdgeProxy && c.NoLb == other.NoLb && c.NoMetrics == other.NoMetrics && c.NoStorage == other.NoStorage && c.Wait == other.Wait && slices.Equal(c.Dns, other.Dns) && slices.Equal(c.Mounts, other.Mounts) && slices.Equal(c.Publish, other.Publish)
}

type NodePowerTag uint8

const (
	NodePowerRunning NodePowerTag = iota
	NodePowerStopped
)

type NodePower struct {
	Tag NodePowerTag
}

func NodePowerFor(state string) (NodePower, bool) {
	switch state {
	case "running":
		return MakeNodePowerRunning(), true
	case "stopped":
		return MakeNodePowerStopped(), true
	default:
		return NodePower{}, false
	}
}

func IsReady(cluster Cluster) bool {
	return cluster.TotalNodes > 0 && cluster.RunningNodes == cluster.TotalNodes
}
