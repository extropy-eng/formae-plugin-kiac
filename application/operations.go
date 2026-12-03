package application

import (
	"context"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

func (a *Application) DeleteResume(nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     true,
	})
}

func (a *Application) ReadResume(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, nonce := domain.SplitId(nativeId)
	check := a.reader.FindCluster(ctx, target, clusterName)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	parentExists := check.OkVal.IsSome()
	if !parentExists {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "cluster not found: "+clusterName))
	}
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesResume(domain.Resume{
		Id:          nativeId,
		ClusterName: clusterName,
		Nonce:       nonce,
	}))
}

func (a *Application) CreateResume(_ context.Context, target domain.TargetConfig, spec domain.ResumeSpec) lisette.Result[CreateOutcome, domain.Failure] {
	check := domain.ResolveCompositeId(spec.Id, spec.ClusterName, spec.Nonce)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
	}
	clusterName := check.OkVal.First
	nativeId := check.OkVal.Third
	handle := a.lifecycle.StartResumeCluster(target, clusterName)
	a.ops.Put(nativeId, clusterName, handle)
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:   nativeId,
		RequestId:  nativeId,
		Status:     MakeCreateStatusInProgress(),
		Message:    "resuming cluster " + clusterName,
		Properties: MakeResourcePropertiesNone(),
	})
}

func (a *Application) DeleteVerification(nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     true,
	})
}

func (a *Application) ReadVerification(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	check := a.verifier.VerifyCluster(ctx, target, nativeId)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	verification := check.OkVal
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesVerification(verification))
}

func (a *Application) CreateVerification(spec domain.VerificationSpec) lisette.Result[CreateOutcome, domain.Failure] {
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:   spec.ClusterName,
		RequestId:  "",
		Status:     MakeCreateStatusSuccess(),
		Message:    "",
		Properties: MakeResourcePropertiesNone(),
	})
}

func (a *Application) DeleteImage(nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     true,
	})
}

func (a *Application) ReadImage(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, image := domain.SplitId(nativeId)
	check := a.reader.FindCluster(ctx, target, clusterName)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	parentExists := check.OkVal.IsSome()
	if !parentExists {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "cluster not found: "+clusterName))
	}
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesImage(domain.Image{
		Id:          nativeId,
		ClusterName: clusterName,
		Image:       image,
	}))
}

func (a *Application) CreateImage(ctx context.Context, target domain.TargetConfig, spec domain.ImageSpec) lisette.Result[CreateOutcome, domain.Failure] {
	check := domain.ResolveCompositeId(spec.Id, spec.ClusterName, spec.Image)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
	}
	baseCluster := check.OkVal.First
	baseImage := check.OkVal.Second
	nativeId := check.OkVal.Third
	check2 := a.imageLoader.LoadImage(ctx, target, baseCluster, baseImage)
	if check2.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check2.ErrVal)
	}
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:  nativeId,
		RequestId: nativeId,
		Status:    MakeCreateStatusSuccess(),
		Message:   "",
		Properties: MakeResourcePropertiesImage(domain.Image{
			Id:          nativeId,
			ClusterName: baseCluster,
			Image:       baseImage,
		}),
	})
}

func (a *Application) DeleteGpuCompat(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	clusterName, namespace := domain.SplitId(nativeId)
	check := a.gpuCompat.SetGpuCompat(ctx, target, clusterName, namespace, false, false)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[DeleteOutcome, domain.Failure](check.ErrVal)
	}
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     false,
	})
}

func (a *Application) UpdateGpuCompat(ctx context.Context, target domain.TargetConfig, nativeId string, desired domain.GpuCompatSpec) lisette.Result[UpdateOutcome, domain.Failure] {
	check := domain.ResolveCompositeId(nativeId, desired.ClusterName, desired.Namespace)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check.ErrVal)
	}
	clusterName := check.OkVal.First
	namespace := check.OkVal.Second
	resolvedId := check.OkVal.Third
	check2 := a.gpuCompat.SetGpuCompat(ctx, target, clusterName, namespace, desired.Enabled, false)
	if check2.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check2.ErrVal)
	}
	return lisette.MakeResultOk[UpdateOutcome, domain.Failure](UpdateOutcome{
		NativeId: resolvedId,
		Properties: MakeResourcePropertiesGpuCompat(domain.GpuCompat{
			Id:          resolvedId,
			ClusterName: clusterName,
			Namespace:   namespace,
			Enabled:     desired.Enabled,
		}),
	})
}

func (a *Application) ReadGpuCompat(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, namespace := domain.SplitId(nativeId)
	check := a.reader.FindCluster(ctx, target, clusterName)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	parentExists := check.OkVal.IsSome()
	if !parentExists {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "cluster not found: "+clusterName))
	}
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesGpuCompatState(domain.GpuCompatState{
		Id:          nativeId,
		ClusterName: clusterName,
		Namespace:   namespace,
	}))
}

func (a *Application) CreateGpuCompat(ctx context.Context, target domain.TargetConfig, spec domain.GpuCompatSpec) lisette.Result[CreateOutcome, domain.Failure] {
	check := domain.ResolveCompositeId(spec.Id, spec.ClusterName, spec.Namespace)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
	}
	clusterName := check.OkVal.First
	namespace := check.OkVal.Second
	nativeId := check.OkVal.Third
	check2 := a.gpuCompat.SetGpuCompat(ctx, target, clusterName, namespace, spec.Enabled, spec.RotateCertificate)
	if check2.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check2.ErrVal)
	}
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:  nativeId,
		RequestId: nativeId,
		Status:    MakeCreateStatusSuccess(),
		Message:   "",
		Properties: MakeResourcePropertiesGpuCompat(domain.GpuCompat{
			Id:          nativeId,
			ClusterName: clusterName,
			Namespace:   namespace,
			Enabled:     spec.Enabled,
		}),
	})
}
