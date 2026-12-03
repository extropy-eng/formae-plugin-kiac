package formae

import (
	"encoding/json"
	"slices"

	"github.com/extropy-eng/formae-plugin-kiac/application"
	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

type ClusterNodeOutput struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Ip      string `json:"ip"`
	Image   string `json:"image"`
	Created string `json:"created"`
}

func (c ClusterNodeOutput) Equals(other ClusterNodeOutput) bool {
	return c.Name == other.Name && c.State == other.State && c.Ip == other.Ip && c.Image == other.Image && c.Created == other.Created
}

type NodeOutput struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Name        string `json:"name"`
	State       string `json:"state"`
	Ip          string `json:"ip"`
	Image       string `json:"image"`
	Created     string `json:"created"`
}

func (n NodeOutput) Equals(other NodeOutput) bool {
	return n.Id == other.Id && n.ClusterName == other.ClusterName && n.Name == other.Name && n.State == other.State && n.Ip == other.Ip && n.Image == other.Image && n.Created == other.Created
}

type ClusterOutput struct {
	Name                string              `json:"name"`
	Status              string              `json:"status"`
	RunningNodes        int                 `json:"runningNodes"`
	TotalNodes          int                 `json:"totalNodes"`
	InstalledK8sVersion string              `json:"installedK8sVersion"`
	Created             string              `json:"created"`
	Nodes               []ClusterNodeOutput `json:"nodes"`
}

func (c ClusterOutput) Equals(other ClusterOutput) bool {
	return c.Name == other.Name && c.Status == other.Status && c.RunningNodes == other.RunningNodes && c.TotalNodes == other.TotalNodes && c.InstalledK8sVersion == other.InstalledK8sVersion && c.Created == other.Created && slices.EqualFunc(c.Nodes, other.Nodes, func(a, b ClusterNodeOutput) bool { return a.Equals(b) })
}

type GpuCompatStateOutput struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Namespace   string `json:"namespace"`
}

type ImageOutput struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Image       string `json:"image"`
}

type CheckOutput struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type VerificationOutput struct {
	ClusterName string        `json:"clusterName"`
	Healthy     bool          `json:"healthy"`
	CheckedAt   string        `json:"checkedAt"`
	Duration    string        `json:"duration"`
	Checks      []CheckOutput `json:"checks"`
}

type ResumeOutput struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Nonce       string `json:"nonce"`
}

func encode[T any](value T) string {
	return lisette.ResultMapOr(lisette.ResultFromPair[[]byte](json.Marshal(value)), "", func(text []byte) string {
		return string(text)
	})
}

func clusterNodeOutput(node domain.Node) ClusterNodeOutput {
	return ClusterNodeOutput{
		Name:    node.Name,
		State:   node.State,
		Ip:      node.Ip,
		Image:   node.Image,
		Created: node.Created,
	}
}

func nodeOutput(cluster string, node domain.Node) NodeOutput {
	return NodeOutput{
		Id:          cluster + "/" + node.Name,
		ClusterName: cluster,
		Name:        node.Name,
		State:       node.State,
		Ip:          node.Ip,
		Image:       node.Image,
		Created:     node.Created,
	}
}

func EncodeProperties(props application.ResourceProperties) string {
	switch props.Tag {
	case application.ResourcePropertiesNone:
		return ""
	case application.ResourcePropertiesCluster:
		cluster := props.Cluster
		result := make([]ClusterNodeOutput, len(cluster.Nodes))
		for i, v := range cluster.Nodes {
			result[i] = clusterNodeOutput(v)
		}
		return encode(ClusterOutput{
			Name:                cluster.Name,
			Status:              cluster.Status,
			RunningNodes:        cluster.RunningNodes,
			TotalNodes:          cluster.TotalNodes,
			InstalledK8sVersion: cluster.K8sVersion,
			Created:             cluster.Created,
			Nodes:               result,
		})
	case application.ResourcePropertiesNode:
		return encode(nodeOutput(props.NodeCluster, props.Node))
	case application.ResourcePropertiesGpuCompat:
		gpu := props.GpuCompat
		return encode(GpuCompatStateOutput{
			Id:          gpu.Id,
			ClusterName: gpu.ClusterName,
			Namespace:   gpu.Namespace,
		})
	case application.ResourcePropertiesGpuCompatState:
		state := props.GpuCompatState
		return encode(GpuCompatStateOutput{
			Id:          state.Id,
			ClusterName: state.ClusterName,
			Namespace:   state.Namespace,
		})
	case application.ResourcePropertiesImage:
		image := props.Image
		return encode(ImageOutput{
			Id:          image.Id,
			ClusterName: image.ClusterName,
			Image:       image.Image,
		})
	case application.ResourcePropertiesVerification:
		verification := props.Verification
		result2 := make([]CheckOutput, len(verification.Checks))
		for i2, check := range verification.Checks {
			result2[i2] = CheckOutput{
				Id:     check.Id,
				Name:   check.Name,
				Status: check.Status,
				Detail: check.Detail,
			}
		}
		return encode(VerificationOutput{
			ClusterName: verification.ClusterName,
			Healthy:     verification.Healthy,
			CheckedAt:   verification.CheckedAt,
			Duration:    verification.Duration,
			Checks:      result2,
		})
	default:
		resume := props.Resume
		return encode(ResumeOutput{
			Id:          resume.Id,
			ClusterName: resume.ClusterName,
			Nonce:       resume.Nonce,
		})
	}
}

type MountPropsRaw struct {
	Source   string `json:"source"`
	Target   string `json:"target"`
	Readonly bool   `json:"readonly"`
}

type PortMappingPropsRaw struct {
	HostIp        string `json:"hostIp"`
	HostPort      int    `json:"hostPort"`
	ContainerPort int    `json:"containerPort"`
	Protocol      string `json:"protocol"`
}

type ClusterPropsRaw struct {
	Name                string                `json:"name"`
	Distro              string                `json:"distro"`
	Cni                 string                `json:"cni"`
	Workers             int                   `json:"workers"`
	Cpus                string                `json:"cpus"`
	Memory              string                `json:"memory"`
	CpMemory            string                `json:"cpMemory"`
	K8sVersion          string                `json:"k8sVersion"`
	Image               string                `json:"image"`
	Kernel              string                `json:"kernel"`
	IpFamily            string                `json:"ipFamily"`
	Virtualization      bool                  `json:"virtualization"`
	RegistryCas         map[string]string     `json:"registryCAs"`
	K3sControlplaneArgs []string              `json:"k3sControlplaneArgs"`
	K3sWorkerArgs       []string              `json:"k3sWorkerArgs"`
	Observability       bool                  `json:"observability"`
	GpuWorkers          int                   `json:"gpuWorkers"`
	GpuImage            string                `json:"gpuImage"`
	GpuDiskSize         string                `json:"gpuDiskSize"`
	GpuResourceDriver   string                `json:"gpuResourceDriver"`
	Gateway             bool                  `json:"gateway"`
	NoEdgeProxy         bool                  `json:"noEdgeProxy"`
	NoLb                bool                  `json:"noLb"`
	NoMetrics           bool                  `json:"noMetrics"`
	NoStorage           bool                  `json:"noStorage"`
	Wait                string                `json:"wait"`
	Dns                 []string              `json:"dns"`
	Mounts              []MountPropsRaw       `json:"mounts"`
	Publish             []PortMappingPropsRaw `json:"publish"`
}

type NodePropsRaw struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Name        string `json:"name"`
	State       string `json:"state"`
}

type GpuCompatPropsRaw struct {
	Id                string `json:"id"`
	ClusterName       string `json:"clusterName"`
	Namespace         string `json:"namespace"`
	Enabled           bool   `json:"enabled"`
	RotateCertificate bool   `json:"rotateCertificate"`
}

type ImagePropsRaw struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Image       string `json:"image"`
}

type VerificationPropsRaw struct {
	ClusterName string `json:"clusterName"`
}

type ResumePropsRaw struct {
	Id          string `json:"id"`
	ClusterName string `json:"clusterName"`
	Nonce       string `json:"nonce"`
}

func invalid(error_ string) domain.Failure {
	return domain.Fail(domain.MakeErrorKindInvalidRequest(), "invalid properties: "+error_)
}

func DecodeClusterProps(raw json.RawMessage) lisette.Result[domain.ClusterSpec, domain.Failure] {
	parsed := ClusterPropsRaw{RegistryCas: map[string]string{}}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.ClusterSpec, domain.Failure](invalid(err.Error()))
	}
	authorities := []string{}
	for authority := range parsed.RegistryCas {
		authorities = append(authorities, authority)
	}
	slices.Sort(authorities)
	registryCas := make([]domain.RegistryCASpec, len(authorities))
	for i, authority := range authorities {
		registryCas[i] = domain.RegistryCASpec{
			Authority: authority,
			PemFile:   parsed.RegistryCas[authority],
		}
	}
	field := parsed.Name
	field2 := parsed.Distro
	field3 := parsed.Cni
	field4 := parsed.Workers
	field5 := parsed.Cpus
	field6 := parsed.Memory
	field7 := parsed.CpMemory
	field8 := parsed.K8sVersion
	field9 := parsed.Image
	field10 := parsed.Kernel
	field11 := parsed.IpFamily
	field12 := parsed.Virtualization
	field13 := parsed.K3sControlplaneArgs
	field14 := parsed.K3sWorkerArgs
	field15 := parsed.Observability
	field16 := parsed.GpuWorkers
	field17 := parsed.GpuImage
	field18 := parsed.GpuDiskSize
	field19 := parsed.GpuResourceDriver
	field20 := parsed.Gateway
	field21 := parsed.NoEdgeProxy
	field22 := parsed.NoLb
	field23 := parsed.NoMetrics
	field24 := parsed.NoStorage
	field25 := parsed.Wait
	field26 := parsed.Dns
	result := make([]domain.MountSpec, len(parsed.Mounts))
	for i2, mount := range parsed.Mounts {
		result[i2] = domain.MountSpec{
			Source:   mount.Source,
			Target:   mount.Target,
			Readonly: mount.Readonly,
		}
	}
	result2 := make([]domain.PortMappingSpec, len(parsed.Publish))
	for i3, mapping := range parsed.Publish {
		result2[i3] = domain.PortMappingSpec{
			HostIp:        mapping.HostIp,
			HostPort:      mapping.HostPort,
			ContainerPort: mapping.ContainerPort,
			Protocol:      mapping.Protocol,
		}
	}
	return lisette.MakeResultOk[domain.ClusterSpec, domain.Failure](domain.ClusterSpec{
		Name:                field,
		Distro:              field2,
		Cni:                 field3,
		Workers:             field4,
		Cpus:                field5,
		Memory:              field6,
		CpMemory:            field7,
		K8sVersion:          field8,
		Image:               field9,
		Kernel:              field10,
		IpFamily:            field11,
		Virtualization:      field12,
		RegistryCas:         registryCas,
		K3sControlplaneArgs: field13,
		K3sWorkerArgs:       field14,
		Observability:       field15,
		GpuWorkers:          field16,
		GpuImage:            field17,
		GpuDiskSize:         field18,
		GpuResourceDriver:   field19,
		Gateway:             field20,
		NoEdgeProxy:         field21,
		NoLb:                field22,
		NoMetrics:           field23,
		NoStorage:           field24,
		Wait:                field25,
		Dns:                 field26,
		Mounts:              result,
		Publish:             result2,
	})
}

func DecodeNodeProps(raw json.RawMessage) lisette.Result[domain.NodeSpec, domain.Failure] {
	parsed := NodePropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.NodeSpec, domain.Failure](invalid(err.Error()))
	}
	return lisette.MakeResultOk[domain.NodeSpec, domain.Failure](domain.NodeSpec{
		Id:          parsed.Id,
		ClusterName: parsed.ClusterName,
		Name:        parsed.Name,
		State:       parsed.State,
	})
}

func DecodePriorNode(raw json.RawMessage) domain.NodeSpec {
	parsed := NodePropsRaw{}
	json.Unmarshal(([]byte)(raw), &parsed)
	return domain.NodeSpec{
		Id:          parsed.Id,
		ClusterName: parsed.ClusterName,
		Name:        parsed.Name,
		State:       parsed.State,
	}
}

func DecodeGpuCompat(raw json.RawMessage) lisette.Result[domain.GpuCompatSpec, domain.Failure] {
	parsed := GpuCompatPropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.GpuCompatSpec, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), err.Error()))
	}
	return lisette.MakeResultOk[domain.GpuCompatSpec, domain.Failure](domain.GpuCompatSpec{
		Id:                parsed.Id,
		ClusterName:       parsed.ClusterName,
		Namespace:         parsed.Namespace,
		Enabled:           parsed.Enabled,
		RotateCertificate: parsed.RotateCertificate,
	})
}

func DecodeDesiredGpuCompat(raw json.RawMessage) lisette.Result[domain.GpuCompatSpec, domain.Failure] {
	parsed := GpuCompatPropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.GpuCompatSpec, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), err.Error()))
	}
	return lisette.MakeResultOk[domain.GpuCompatSpec, domain.Failure](domain.GpuCompatSpec{
		Id:                parsed.Id,
		ClusterName:       parsed.ClusterName,
		Namespace:         parsed.Namespace,
		Enabled:           parsed.Enabled,
		RotateCertificate: parsed.RotateCertificate,
	})
}

func DecodeImage(raw json.RawMessage) lisette.Result[domain.ImageSpec, domain.Failure] {
	parsed := ImagePropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.ImageSpec, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), err.Error()))
	}
	return lisette.MakeResultOk[domain.ImageSpec, domain.Failure](domain.ImageSpec{
		Id:          parsed.Id,
		ClusterName: parsed.ClusterName,
		Image:       parsed.Image,
	})
}

func DecodeVerification(raw json.RawMessage) lisette.Result[domain.VerificationSpec, domain.Failure] {
	parsed := VerificationPropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.VerificationSpec, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), err.Error()))
	}
	return lisette.MakeResultOk[domain.VerificationSpec, domain.Failure](domain.VerificationSpec{ClusterName: parsed.ClusterName})
}

func DecodeResume(raw json.RawMessage) lisette.Result[domain.ResumeSpec, domain.Failure] {
	parsed := ResumePropsRaw{}
	err := json.Unmarshal(([]byte)(raw), &parsed)
	if err != nil {
		return lisette.MakeResultErr[domain.ResumeSpec, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), err.Error()))
	}
	return lisette.MakeResultOk[domain.ResumeSpec, domain.Failure](domain.ResumeSpec{
		Id:          parsed.Id,
		ClusterName: parsed.ClusterName,
		Nonce:       parsed.Nonce,
	})
}
