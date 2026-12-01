package application

import (
	"context"
	"time"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

func (a *Application) CheckStatus(ctx context.Context, target domain.TargetConfig, requestId, nativeId string) StatusOutcome {
	operation, ok := a.ops.Get(requestId)
	clusterName := lisette.OptionMapOr(lisette.OptionFromCommaOk[Operation](operation, ok), requestId, func(op Operation) string {
		return op.Cluster
	})
	snapshot := lisette.OptionMap(lisette.OptionFromCommaOk[Operation](operation, ok), func(op Operation) domain.ProcessSnapshot {
		return op.Handle.Snapshot()
	})
	waitSeconds := target.DefaultWaitSeconds
	if snapshot.Tag == lisette.OptionSome {
		state := snapshot.SomeVal
		if state.Done && state.Error.IsSome() {
			return StatusOutcome{
				Tag:     StatusOutcomeFailure,
				Failure: domain.Fail(domain.MakeErrorKindGeneralServiceException(), state.Error.UnwrapOr("")),
			}
		}
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(int64(target.StatusTimeoutSeconds))*time.Second)
	defer cancel()
	subject := a.reader.FindCluster(probeCtx, target, clusterName)
	if subject.Tag == lisette.ResultOk {
		if subject.OkVal.Tag == lisette.OptionSome {
			cluster := subject.OkVal.SomeVal
			resolvedId := outcomeId(nativeId, cluster.Name)
			if domain.IsReady(cluster) {
				return StatusOutcome{
					Tag:        StatusOutcomeSuccess,
					NativeId:   resolvedId,
					Properties: MakeResourcePropertiesCluster(cluster),
				}
			} else if convergenceExpired(snapshot, lisette.MakeOptionSome(cluster), waitSeconds) {
				return StatusOutcome{
					Tag:     StatusOutcomeFailure,
					Failure: timeoutFailure(clusterName),
				}
			}
			return StatusOutcome{
				Tag:      StatusOutcomeInProgress,
				NativeId: resolvedId,
				Message:  cluster.Status,
			}
		}
		if convergenceExpired(snapshot, lisette.MakeOptionNone[domain.Cluster](), waitSeconds) {
			return StatusOutcome{
				Tag:     StatusOutcomeFailure,
				Failure: timeoutFailure(clusterName),
			}
		}
		return StatusOutcome{
			Tag:      StatusOutcomeInProgress,
			NativeId: outcomeId(nativeId, clusterName),
			Message:  "waiting for cluster " + clusterName,
		}
	}
	failure := subject.ErrVal
	if convergenceExpired(snapshot, lisette.MakeOptionNone[domain.Cluster](), waitSeconds) {
		return StatusOutcome{
			Tag:     StatusOutcomeFailure,
			Failure: timeoutFailure(clusterName),
		}
	}
	return StatusOutcome{
		Tag:      StatusOutcomeInProgress,
		NativeId: outcomeId(nativeId, clusterName),
		Message:  failure.Message,
	}
}

func convergenceExpired(snapshot lisette.Option[domain.ProcessSnapshot], cluster lisette.Option[domain.Cluster], waitSeconds int) bool {
	budget := time.Duration(int64(waitSeconds)) * time.Second
	if snapshot.Tag == lisette.OptionSome {
		return time.Since(snapshot.SomeVal.StartedAt) > budget
	}
	if cluster.Tag == lisette.OptionSome {
		if created, err := time.Parse(time.RFC3339Nano, cluster.SomeVal.Created); err == nil {
			return time.Since(created) > budget
		}
	}
	return false
}

func timeoutFailure(clusterName string) domain.Failure {
	return domain.Fail(domain.MakeErrorKindServiceTimeout(), "cluster "+clusterName+" did not converge")
}

func outcomeId(nativeId, fallback string) string {
	if nativeId == "" {
		return fallback
	}
	return nativeId
}
