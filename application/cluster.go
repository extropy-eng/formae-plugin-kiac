package application

import (
	"context"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

func (a *Application) ReadCluster(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	check := a.reader.FindCluster(ctx, target, nativeId)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	subject := check.OkVal
	if subject.Tag == lisette.OptionSome {
		return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesCluster(subject.SomeVal))
	}
	return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "cluster not found: "+nativeId))
}

func (a *Application) ListClusters(ctx context.Context, target domain.TargetConfig) lisette.Result[[]string, domain.Failure] {
	return lisette.ResultMap(a.reader.ListClusters(ctx, target), func(clusters []domain.Cluster) []string {
		result := make([]string, len(clusters))
		for i, cluster := range clusters {
			result[i] = cluster.Name
		}
		return result
	})
}

func (a *Application) CreateCluster(ctx context.Context, target domain.TargetConfig, spec domain.ClusterSpec) lisette.Result[CreateOutcome, domain.Failure] {
	if spec.Name == "" {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), "name is required"))
	}
	check := a.reader.FindCluster(ctx, target, spec.Name)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
	}
	subject := check.OkVal
	if subject.Tag == lisette.OptionSome {
		cluster := subject.SomeVal
		if domain.IsReady(cluster) {
			return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
				NativeId:   cluster.Name,
				RequestId:  cluster.Name,
				Status:     MakeCreateStatusSuccess(),
				Message:    "",
				Properties: MakeResourcePropertiesCluster(cluster),
			})
		}
		return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
			NativeId:   cluster.Name,
			RequestId:  cluster.Name,
			Status:     MakeCreateStatusInProgress(),
			Message:    cluster.Status,
			Properties: MakeResourcePropertiesNone(),
		})
	}
	handle := a.lifecycle.StartCreateCluster(target, spec)
	a.ops.Put(spec.Name, spec.Name, handle)
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:   spec.Name,
		RequestId:  spec.Name,
		Status:     MakeCreateStatusInProgress(),
		Message:    "creating cluster " + spec.Name,
		Properties: MakeResourcePropertiesNone(),
	})
}

func (a *Application) DeleteCluster(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	check := a.reader.FindCluster(ctx, target, nativeId)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[DeleteOutcome, domain.Failure](check.ErrVal)
	}
	existing := check.OkVal.IsSome()
	if existing {
		check2 := a.lifecycle.DeleteCluster(ctx, target, nativeId)
		if check2.Tag != lisette.ResultOk {
			return lisette.MakeResultErr[DeleteOutcome, domain.Failure](check2.ErrVal)
		}
	}
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     !existing,
	})
}
