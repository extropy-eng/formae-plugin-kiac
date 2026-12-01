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

func (a *Application) ReadResume(nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, nonce := domain.SplitId(nativeId)
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesResume(domain.Resume{
		Id:          nativeId,
		ClusterName: clusterName,
		Nonce:       nonce,
	}))
}

func (a *Application) CreateResume(_ context.Context, target domain.TargetConfig, spec domain.ResumeSpec) lisette.Result[CreateOutcome, domain.Failure] {
	var clusterName string
	if spec.ClusterName == "" {
		ret, ret2 := domain.SplitId(spec.Id)
		tup := lisette.MakeTuple2(ret, ret2)
		clusterName = tup.First
	} else {
		clusterName = spec.ClusterName
	}
	var nativeId string
	if spec.Id == "" {
		nativeId = clusterName + "/" + spec.Nonce
	} else {
		nativeId = spec.Id
	}
	handle := a.lifecycle.StartResumeCluster(target, clusterName)
	a.ops.Put(clusterName, handle)
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:   nativeId,
		RequestId:  clusterName,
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

func (a *Application) ReadImage(nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, image := domain.SplitId(nativeId)
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesImage(domain.Image{
		Id:          nativeId,
		ClusterName: clusterName,
		Image:       image,
	}))
}

func (a *Application) CreateImage(ctx context.Context, target domain.TargetConfig, spec domain.ImageSpec) lisette.Result[CreateOutcome, domain.Failure] {
	var tmp lisette.Tuple2[string, string]
	if spec.ClusterName == "" || spec.Image == "" {
		ret, ret2 := domain.SplitId(spec.Id)
		tup := lisette.MakeTuple2(ret, ret2)
		tmp = tup
	} else {
		tmp = lisette.MakeTuple2[string, string](spec.ClusterName, spec.Image)
	}
	baseCluster := tmp.First
	baseImage := tmp.Second
	var nativeId string
	if spec.Id == "" {
		nativeId = baseCluster + "/" + baseImage
	} else {
		nativeId = spec.Id
	}
	check := a.imageLoader.LoadImage(ctx, target, baseCluster, baseImage)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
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
	baseCluster, baseNamespace := domain.SplitId(nativeId)
	var clusterName string
	if desired.ClusterName == "" {
		clusterName = baseCluster
	} else {
		clusterName = desired.ClusterName
	}
	var namespace string
	if desired.Namespace == "" {
		namespace = baseNamespace
	} else {
		namespace = desired.Namespace
	}
	check := a.gpuCompat.SetGpuCompat(ctx, target, clusterName, namespace, desired.Enabled, false)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check.ErrVal)
	}
	return lisette.MakeResultOk[UpdateOutcome, domain.Failure](UpdateOutcome{
		NativeId: nativeId,
		Properties: MakeResourcePropertiesGpuCompat(domain.GpuCompat{
			Id:          nativeId,
			ClusterName: clusterName,
			Namespace:   namespace,
			Enabled:     desired.Enabled,
		}),
	})
}

func (a *Application) ReadGpuCompat(nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, namespace := domain.SplitId(nativeId)
	return lisette.MakeResultOk[ResourceProperties, domain.Failure](MakeResourcePropertiesGpuCompatState(domain.GpuCompatState{
		Id:          nativeId,
		ClusterName: clusterName,
		Namespace:   namespace,
	}))
}

func (a *Application) CreateGpuCompat(ctx context.Context, target domain.TargetConfig, spec domain.GpuCompatSpec) lisette.Result[CreateOutcome, domain.Failure] {
	var tmp lisette.Tuple2[string, string]
	if spec.ClusterName != "" && spec.Namespace != "" {
		tmp = lisette.MakeTuple2[string, string](spec.ClusterName, spec.Namespace)
	} else {
		ret, ret2 := domain.SplitId(spec.Id)
		tup := lisette.MakeTuple2(ret, ret2)
		tmp = tup
	}
	clusterName := tmp.First
	namespace := tmp.Second
	var nativeId string
	if spec.Id == "" {
		nativeId = clusterName + "/" + namespace
	} else {
		nativeId = spec.Id
	}
	check := a.gpuCompat.SetGpuCompat(ctx, target, clusterName, namespace, spec.Enabled, spec.RotateCertificate)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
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
