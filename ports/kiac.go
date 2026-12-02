package ports

import (
	"context"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

type ClusterReader interface {
	ListClusters(context.Context, domain.TargetConfig) lisette.Result[[]domain.Cluster, domain.Failure]
	FindCluster(context.Context, domain.TargetConfig, string) lisette.Result[lisette.Option[domain.Cluster], domain.Failure]
}

type ClusterLifecycle interface {
	StartCreateCluster(domain.TargetConfig, domain.ClusterSpec) OperationHandle
	StartResumeCluster(domain.TargetConfig, string) OperationHandle
	DeleteCluster(context.Context, domain.TargetConfig, string) lisette.Result[struct{}, domain.Failure]
}

type NodePowerController interface {
	SetNodePower(context.Context, domain.TargetConfig, string, string, domain.NodePower) lisette.Result[struct{}, domain.Failure]
}

type ImageLoader interface {
	LoadImage(context.Context, domain.TargetConfig, string, string) lisette.Result[struct{}, domain.Failure]
}

type GpuCompatController interface {
	SetGpuCompat(context.Context, domain.TargetConfig, string, string, bool, bool) lisette.Result[struct{}, domain.Failure]
}

type ClusterVerifier interface {
	VerifyCluster(context.Context, domain.TargetConfig, string) lisette.Result[domain.Verification, domain.Failure]
}

type OperationHandle interface {
	Snapshot() domain.ProcessSnapshot
}
