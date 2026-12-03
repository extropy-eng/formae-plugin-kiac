package kiac

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	"github.com/extropy-eng/formae-plugin-kiac/ports"
	lisette "github.com/ivov/lisette/prelude"
)

type KiacCli struct{}

func (k KiacCli) ListClusters(ctx context.Context, target domain.TargetConfig) lisette.Result[[]domain.Cluster, domain.Failure] {
	return ListClusters(ctx, target)
}

func (k KiacCli) FindCluster(ctx context.Context, target domain.TargetConfig, name string) lisette.Result[lisette.Option[domain.Cluster], domain.Failure] {
	return FindCluster(ctx, target, name)
}

func (k KiacCli) StartCreateCluster(target domain.TargetConfig, spec domain.ClusterSpec) ports.OperationHandle {
	return StartProcess(target, ClusterCreateArgs(spec))
}

func (k KiacCli) StartResumeCluster(target domain.TargetConfig, cluster string) ports.OperationHandle {
	return StartProcess(target, []string{"resume", "cluster", "--name", cluster})
}

func (k KiacCli) DeleteCluster(ctx context.Context, target domain.TargetConfig, name string) lisette.Result[struct{}, domain.Failure] {
	return lisette.ResultMap(RunKiac(ctx, target, []string{"delete", "cluster", "--name", name}), func(_ ProcResult) struct{} {
		return struct{}{}
	})
}

func (k KiacCli) SetNodePower(ctx context.Context, target domain.TargetConfig, cluster, node string, power domain.NodePower) lisette.Result[struct{}, domain.Failure] {
	return lisette.ResultMap(RunKiac(ctx, target, []string{NodePowerVerb(power), "node", node, "--name", cluster}), func(_ ProcResult) struct{} {
		return struct{}{}
	})
}

func (k KiacCli) LoadImage(ctx context.Context, target domain.TargetConfig, cluster, image string) lisette.Result[struct{}, domain.Failure] {
	return lisette.ResultMap(RunKiac(ctx, target, []string{"load", "image", image, "--name", cluster}), func(_ ProcResult) struct{} {
		return struct{}{}
	})
}

func (k KiacCli) SetGpuCompat(ctx context.Context, target domain.TargetConfig, cluster, namespace string, enabled, rotate bool) lisette.Result[struct{}, domain.Failure] {
	var verb string
	if enabled {
		verb = "enable"
	} else {
		verb = "disable"
	}
	return lisette.ResultMap(RunKiac(ctx, target, GpuCompatArgs(verb, cluster, namespace, rotate)), func(_ ProcResult) struct{} {
		return struct{}{}
	})
}

func (k KiacCli) VerifyCluster(ctx context.Context, target domain.TargetConfig, cluster string) lisette.Result[domain.Verification, domain.Failure] {
	check := RunKiac(ctx, target, []string{"verify", "cluster", "--name", cluster, "-o", "json"})
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[domain.Verification, domain.Failure](check.ErrVal)
	}
	result := check.OkVal
	raw := VerificationRaw{}
	err := json.Unmarshal(([]byte)(result.Stdout), &raw)
	if err != nil {
		var tmp domain.Failure
		tmp = domain.Fail(domain.MakeErrorKindInternalFailure(), "invalid verify output")
		return lisette.MakeResultErr[domain.Verification, domain.Failure](tmp)
	}
	return lisette.MakeResultOk[domain.Verification, domain.Failure](raw.ToDomain(cluster))
}

func fetchClusters(ctx context.Context, target domain.TargetConfig) lisette.Result[[]KiacCluster, domain.Failure] {
	check := RunKiac(ctx, target, []string{"get", "clusters", "-o", "json"})
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[[]KiacCluster, domain.Failure](check.ErrVal)
	}
	result := check.OkVal
	output := strings.TrimSpace(result.Stdout)
	if output == "" || output == "null" {
		return lisette.MakeResultOk[[]KiacCluster, domain.Failure]([]KiacCluster{})
	} else if strings.HasPrefix(output, "{") {
		cluster := KiacCluster{}
		err := json.Unmarshal(([]byte)(output), &cluster)
		if err != nil {
			var tmp domain.Failure
			tmp = domain.Fail(domain.MakeErrorKindGeneralServiceException(), "parse kiac clusters: "+err.Error())
			return lisette.MakeResultErr[[]KiacCluster, domain.Failure](tmp)
		}
		return lisette.MakeResultOk[[]KiacCluster, domain.Failure]([]KiacCluster{cluster})
	}
	clusters := []KiacCluster{}
	err := json.Unmarshal(([]byte)(output), &clusters)
	if err != nil {
		var tmp2 domain.Failure
		tmp2 = domain.Fail(domain.MakeErrorKindGeneralServiceException(), "parse kiac clusters: "+err.Error())
		return lisette.MakeResultErr[[]KiacCluster, domain.Failure](tmp2)
	}
	return lisette.MakeResultOk[[]KiacCluster, domain.Failure](clusters)
}

func ListClusters(ctx context.Context, target domain.TargetConfig) lisette.Result[[]domain.Cluster, domain.Failure] {
	return lisette.ResultMap(fetchClusters(ctx, target), func(clusters []KiacCluster) []domain.Cluster {
		result := make([]domain.Cluster, len(clusters))
		for i, cluster := range clusters {
			result[i] = cluster.ToDomain()
		}
		return result
	})
}

func FindCluster(ctx context.Context, target domain.TargetConfig, name string) lisette.Result[lisette.Option[domain.Cluster], domain.Failure] {
	return lisette.ResultMap(fetchClusters(ctx, target), func(clusters []KiacCluster) lisette.Option[domain.Cluster] {
		result := lisette.MakeOptionNone[KiacCluster]()
		for _, c := range clusters {
			if c.Name == name {
				result = lisette.MakeOptionSome[KiacCluster](c)
				break
			}
		}
		return lisette.OptionMap(result, func(c KiacCluster) domain.Cluster {
			return c.ToDomain()
		})
	})
}
