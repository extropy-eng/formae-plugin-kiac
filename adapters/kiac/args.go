package kiac

import (
	"fmt"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
)

func NodePowerVerb(power domain.NodePower) string {
	if power.Tag == domain.NodePowerRunning {
		return "start"
	}
	return "stop"
}

func GpuCompatArgs(verb, cluster, namespace string, rotate bool) []string {
	args := []string{"gpu", "compat", verb, "--name", cluster, "--namespace", namespace}
	if rotate && verb == "enable" {
		args = append(args, "--rotate-certificate")
	}
	return args
}

func ClusterCreateArgs(spec domain.ClusterSpec) []string {
	args := []string{"create", "cluster", "--name", spec.Name}
	if spec.Distro != "" {
		args = append(args, "--distro")
		args = append(args, spec.Distro)
	}
	if spec.Distro != "k3s" && spec.Cni != "" {
		args = append(args, "--cni")
		args = append(args, spec.Cni)
	}
	if spec.Cpus != "" {
		args = append(args, "--cpus")
		args = append(args, spec.Cpus)
	}
	if spec.Memory != "" {
		args = append(args, "--memory")
		args = append(args, spec.Memory)
	}
	if spec.CpMemory != "" {
		args = append(args, "--cp-memory")
		args = append(args, spec.CpMemory)
	}
	if spec.K8sVersion != "" {
		args = append(args, "--k8s-version")
		args = append(args, spec.K8sVersion)
	}
	if spec.Image != "" {
		args = append(args, "--image")
		args = append(args, spec.Image)
	}
	if spec.Kernel != "" {
		args = append(args, "--kernel")
		args = append(args, spec.Kernel)
	}
	if spec.IpFamily != "" {
		args = append(args, "--ip-family")
		args = append(args, spec.IpFamily)
	}
	if spec.Virtualization {
		args = append(args, "--virtualization")
	}
	for _, ca := range spec.RegistryCas {
		args = append(args, "--registry-ca")
		args = append(args, ca.Authority+"="+ca.PemFile)
	}
	for _, arg := range spec.K3sControlplaneArgs {
		args = append(args, "--k3s-controlplane-arg")
		args = append(args, arg)
	}
	for _, arg := range spec.K3sWorkerArgs {
		args = append(args, "--k3s-worker-arg")
		args = append(args, arg)
	}
	if spec.Observability {
		args = append(args, "--observability")
	}
	if spec.Workers > 0 {
		args = append(args, "--workers")
		args = append(args, fmt.Sprint(spec.Workers))
	}
	if spec.GpuWorkers > 0 {
		args = append(args, "--gpu-workers")
		args = append(args, fmt.Sprint(spec.GpuWorkers))
	}
	if spec.GpuImage != "" {
		args = append(args, "--gpu-image")
		args = append(args, spec.GpuImage)
	}
	if spec.GpuDiskSize != "" {
		args = append(args, "--gpu-disk-size")
		args = append(args, spec.GpuDiskSize)
	}
	if spec.GpuResourceDriver != "" {
		args = append(args, "--gpu-resource-driver")
		args = append(args, spec.GpuResourceDriver)
	}
	if spec.Gateway {
		args = append(args, "--gateway")
	}
	if spec.NoEdgeProxy {
		args = append(args, "--no-edge-proxy")
	}
	if spec.NoLb {
		args = append(args, "--no-lb")
	}
	if spec.NoMetrics {
		args = append(args, "--no-metrics")
	}
	if spec.NoStorage {
		args = append(args, "--no-storage")
	}
	if spec.Wait != "" {
		args = append(args, "--wait")
		args = append(args, spec.Wait)
	}
	for _, dns := range spec.Dns {
		args = append(args, "--dns")
		args = append(args, dns)
	}
	for _, mount := range spec.Mounts {
		var readonly string
		if mount.Readonly {
			readonly = ",readonly"
		} else {
			readonly = ""
		}
		args = append(args, "--mount")
		args = append(args, "type=bind,source="+mount.Source+",target="+mount.Target+readonly)
	}
	for _, mapping := range spec.Publish {
		var host string
		if mapping.HostIp == "" {
			host = ""
		} else {
			host = mapping.HostIp + ":"
		}
		args = append(args, "-p")
		args = append(args, fmt.Sprintf("%s%d:%d/%s", host, mapping.HostPort, mapping.ContainerPort, mapping.Protocol))
	}
	return args
}
