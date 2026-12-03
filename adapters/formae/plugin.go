package formae

import (
	"context"

	"github.com/extropy-eng/formae-plugin-kiac/application"
	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
	"github.com/platform-engineering-labs/formae/pkg/model"
	"github.com/platform-engineering-labs/formae/pkg/plugin/resource"
)

const TypeCluster = "KIAC::Cluster::Cluster"

const TypeNode = "KIAC::Cluster::Node"

const TypeGpuCompat = "KIAC::GPU::Compat"

const TypeImage = "KIAC::Cluster::Image"

const TypeVerification = "KIAC::Cluster::Verification"

const TypeResume = "KIAC::Cluster::Resume"

type Plugin struct {
	app application.Application
}

func unsupported(resourceType string) domain.Failure {
	return domain.Fail(domain.MakeErrorKindInvalidRequest(), "unsupported resource type: "+resourceType)
}

func NewPlugin(app application.Application) Plugin {
	return Plugin{app: app}
}

func (p Plugin) RateLimit() model.RateLimitConfig {
	return model.RateLimitConfig{
		Scope:                            model.RateLimitScopeNamespace,
		MaxRequestsPerSecondForNamespace: 1,
	}
}

func (p Plugin) DiscoveryFilters() []model.MatchFilter {
	return []model.MatchFilter{{
		ResourceTypes: []string{TypeNode},
		Conditions: []model.FilterCondition{{
			PropertyPath:  "$.id",
			PropertyValue: "",
		}},
	}}
}

func (p Plugin) LabelConfig() model.LabelConfig {
	return model.LabelConfig{}
}

func (p *Plugin) Create(ctx context.Context, request *resource.CreateRequest) (*resource.CreateResult, error) {
	observed := Begin(ctx, "create", request.ResourceType)
	created, err := p.create(ctx, request)
	if err != nil {
		return nil, err
	}
	raw := created.ProgressResult
	option := lisette.OptionFromNilable[*resource.ProgressResult](raw, raw == nil)
	outcome := OutcomeFromProgress(option)
	LogOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return created, nil
}

func (p *Plugin) create(ctx context.Context, request *resource.CreateRequest) (*resource.CreateResult, error) {
	if request.ResourceType == TypeCluster {
		var target domain.TargetConfig
		subject := ParseTarget(request.TargetConfig)
		if subject.Tag == lisette.ResultErr {
			return CreateFailure(subject.ErrVal, "", ""), nil
		}
		target = subject.OkVal
		var spec domain.ClusterSpec
		subject2 := DecodeClusterProps(request.Properties)
		if subject2.Tag == lisette.ResultErr {
			return CreateFailure(subject2.ErrVal, "", ""), nil
		}
		spec = subject2.OkVal
		subject3 := p.app.CreateCluster(ctx, target, spec)
		if subject3.Tag == lisette.ResultOk {
			return CreateResult(subject3.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject3.ErrVal, "", spec.Name), nil
	} else if request.ResourceType == TypeNode {
		var target3 domain.TargetConfig
		subject4 := ParseTarget(request.TargetConfig)
		if subject4.Tag == lisette.ResultErr {
			return CreateFailure(subject4.ErrVal, "", ""), nil
		}
		target3 = subject4.OkVal
		var spec3 domain.NodeSpec
		subject5 := DecodeNodeProps(request.Properties)
		if subject5.Tag == lisette.ResultErr {
			return CreateFailure(subject5.ErrVal, "", ""), nil
		}
		spec3 = subject5.OkVal
		var nativeId string
		if spec3.Id == "" {
			nativeId = spec3.ClusterName + "/" + spec3.Name
		} else {
			nativeId = spec3.Id
		}
		subject6 := p.app.CreateNode(ctx, target3, spec3)
		if subject6.Tag == lisette.ResultOk {
			return CreateResult(subject6.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject6.ErrVal, "", nativeId), nil
	} else if request.ResourceType == TypeGpuCompat {
		var target4 domain.TargetConfig
		subject7 := ParseTarget(request.TargetConfig)
		if subject7.Tag == lisette.ResultErr {
			return CreateFailure(subject7.ErrVal, "", ""), nil
		}
		target4 = subject7.OkVal
		var spec4 domain.GpuCompatSpec
		subject8 := DecodeGpuCompat(request.Properties)
		if subject8.Tag == lisette.ResultErr {
			return CreateFailure(subject8.ErrVal, "", ""), nil
		}
		spec4 = subject8.OkVal
		var nativeId string
		if spec4.Id == "" {
			nativeId = spec4.ClusterName + "/" + spec4.Namespace
		} else {
			nativeId = spec4.Id
		}
		subject9 := p.app.CreateGpuCompat(ctx, target4, spec4)
		if subject9.Tag == lisette.ResultOk {
			return CreateResult(subject9.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject9.ErrVal, "", nativeId), nil
	} else if request.ResourceType == TypeImage {
		var target5 domain.TargetConfig
		subject10 := ParseTarget(request.TargetConfig)
		if subject10.Tag == lisette.ResultErr {
			return CreateFailure(subject10.ErrVal, "", ""), nil
		}
		target5 = subject10.OkVal
		var spec5 domain.ImageSpec
		subject11 := DecodeImage(request.Properties)
		if subject11.Tag == lisette.ResultErr {
			return CreateFailure(subject11.ErrVal, "", ""), nil
		}
		spec5 = subject11.OkVal
		var nativeId string
		if spec5.Id == "" {
			nativeId = spec5.ClusterName + "/" + spec5.Image
		} else {
			nativeId = spec5.Id
		}
		subject12 := p.app.CreateImage(ctx, target5, spec5)
		if subject12.Tag == lisette.ResultOk {
			return CreateResult(subject12.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject12.ErrVal, "", nativeId), nil
	} else if request.ResourceType == TypeVerification {
		var spec6 domain.VerificationSpec
		subject13 := DecodeVerification(request.Properties)
		if subject13.Tag == lisette.ResultErr {
			return CreateFailure(subject13.ErrVal, "", ""), nil
		}
		spec6 = subject13.OkVal
		subject14 := p.app.CreateVerification(spec6)
		if subject14.Tag == lisette.ResultOk {
			return CreateResult(subject14.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject14.ErrVal, "", ""), nil
	} else if request.ResourceType == TypeResume {
		var target6 domain.TargetConfig
		subject15 := ParseTarget(request.TargetConfig)
		if subject15.Tag == lisette.ResultErr {
			return CreateFailure(subject15.ErrVal, "", ""), nil
		}
		target6 = subject15.OkVal
		var spec7 domain.ResumeSpec
		subject16 := DecodeResume(request.Properties)
		if subject16.Tag == lisette.ResultErr {
			return CreateFailure(subject16.ErrVal, "", ""), nil
		}
		spec7 = subject16.OkVal
		var nativeId string
		if spec7.Id == "" {
			nativeId = spec7.ClusterName + "/" + spec7.Nonce
		} else {
			nativeId = spec7.Id
		}
		subject17 := p.app.CreateResume(ctx, target6, spec7)
		if subject17.Tag == lisette.ResultOk {
			return CreateResult(subject17.OkVal, EncodeProperties), nil
		}
		return CreateFailure(subject17.ErrVal, "", nativeId), nil
	}
	return CreateFailure(unsupported(request.ResourceType), "", ""), nil
}

func (p *Plugin) Read(ctx context.Context, request *resource.ReadRequest) (*resource.ReadResult, error) {
	observed := Begin(ctx, "read", request.ResourceType)
	read, err := p.read(ctx, request)
	if err != nil {
		return nil, err
	}
	outcome := OutcomeFromRead(read, request.NativeID)
	LogOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return read, nil
}

func (p *Plugin) read(ctx context.Context, request *resource.ReadRequest) (*resource.ReadResult, error) {
	if request.ResourceType == TypeCluster {
		var target domain.TargetConfig
		subject := ParseTarget(request.TargetConfig)
		if subject.Tag == lisette.ResultErr {
			return ReadFailure(TypeCluster, subject.ErrVal.Kind), nil
		}
		target = subject.OkVal
		subject2 := p.app.ReadCluster(ctx, target, request.NativeID)
		if subject2.Tag == lisette.ResultOk {
			return ReadSuccess(TypeCluster, EncodeProperties(subject2.OkVal)), nil
		}
		return ReadFailure(TypeCluster, subject2.ErrVal.Kind), nil
	} else if request.ResourceType == TypeNode {
		var target3 domain.TargetConfig
		subject3 := ParseTarget(request.TargetConfig)
		if subject3.Tag == lisette.ResultErr {
			return ReadFailure(TypeNode, subject3.ErrVal.Kind), nil
		}
		target3 = subject3.OkVal
		subject4 := p.app.ReadNode(ctx, target3, request.NativeID)
		if subject4.Tag == lisette.ResultOk {
			return ReadSuccess(TypeNode, EncodeProperties(subject4.OkVal)), nil
		}
		return ReadFailure(TypeNode, subject4.ErrVal.Kind), nil
	} else if request.ResourceType == TypeGpuCompat {
		var target4 domain.TargetConfig
		subject5 := ParseTarget(request.TargetConfig)
		if subject5.Tag == lisette.ResultErr {
			return ReadFailure(TypeGpuCompat, subject5.ErrVal.Kind), nil
		}
		target4 = subject5.OkVal
		subject6 := p.app.ReadGpuCompat(ctx, target4, request.NativeID)
		if subject6.Tag == lisette.ResultOk {
			return ReadSuccess(TypeGpuCompat, EncodeProperties(subject6.OkVal)), nil
		}
		return ReadFailure(TypeGpuCompat, subject6.ErrVal.Kind), nil
	} else if request.ResourceType == TypeImage {
		var target5 domain.TargetConfig
		subject7 := ParseTarget(request.TargetConfig)
		if subject7.Tag == lisette.ResultErr {
			return ReadFailure(TypeImage, subject7.ErrVal.Kind), nil
		}
		target5 = subject7.OkVal
		subject8 := p.app.ReadImage(ctx, target5, request.NativeID)
		if subject8.Tag == lisette.ResultOk {
			return ReadSuccess(TypeImage, EncodeProperties(subject8.OkVal)), nil
		}
		return ReadFailure(TypeImage, subject8.ErrVal.Kind), nil
	} else if request.ResourceType == TypeVerification {
		var target6 domain.TargetConfig
		subject9 := ParseTarget(request.TargetConfig)
		if subject9.Tag == lisette.ResultErr {
			return ReadFailure(TypeVerification, subject9.ErrVal.Kind), nil
		}
		target6 = subject9.OkVal
		subject10 := p.app.ReadVerification(ctx, target6, request.NativeID)
		if subject10.Tag == lisette.ResultOk {
			return ReadSuccess(TypeVerification, EncodeProperties(subject10.OkVal)), nil
		}
		return ReadFailure(TypeVerification, subject10.ErrVal.Kind), nil
	} else if request.ResourceType == TypeResume {
		var target7 domain.TargetConfig
		subject11 := ParseTarget(request.TargetConfig)
		if subject11.Tag == lisette.ResultErr {
			return ReadFailure(TypeResume, subject11.ErrVal.Kind), nil
		}
		target7 = subject11.OkVal
		subject12 := p.app.ReadResume(ctx, target7, request.NativeID)
		if subject12.Tag == lisette.ResultOk {
			return ReadSuccess(TypeResume, EncodeProperties(subject12.OkVal)), nil
		}
		return ReadFailure(TypeResume, subject12.ErrVal.Kind), nil
	}
	return ReadFailure(request.ResourceType, domain.MakeErrorKindInvalidRequest()), nil
}

func (p *Plugin) Update(ctx context.Context, request *resource.UpdateRequest) (*resource.UpdateResult, error) {
	observed := Begin(ctx, "update", request.ResourceType)
	updated, err := p.update(ctx, request)
	if err != nil {
		return nil, err
	}
	raw := updated.ProgressResult
	option := lisette.OptionFromNilable[*resource.ProgressResult](raw, raw == nil)
	outcome := OutcomeFromProgress(option)
	LogOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return updated, nil
}

func (p *Plugin) update(ctx context.Context, request *resource.UpdateRequest) (*resource.UpdateResult, error) {
	if request.ResourceType == TypeNode {
		var target domain.TargetConfig
		subject := ParseTarget(request.TargetConfig)
		if subject.Tag == lisette.ResultErr {
			return UpdateFailure(subject.ErrVal, request.NativeID), nil
		}
		target = subject.OkVal
		prior := DecodePriorNode(request.PriorProperties)
		var desired domain.NodeSpec
		subject2 := DecodeNodeProps(request.DesiredProperties)
		if subject2.Tag == lisette.ResultErr {
			return UpdateFailure(subject2.ErrVal, request.NativeID), nil
		}
		desired = subject2.OkVal
		subject3 := p.app.UpdateNode(ctx, target, request.NativeID, prior, desired)
		if subject3.Tag == lisette.ResultOk {
			return UpdateResult(subject3.OkVal, EncodeProperties), nil
		}
		return UpdateFailure(subject3.ErrVal, request.NativeID), nil
	} else if request.ResourceType == TypeGpuCompat {
		var target3 domain.TargetConfig
		subject4 := ParseTarget(request.TargetConfig)
		if subject4.Tag == lisette.ResultErr {
			return UpdateFailure(subject4.ErrVal, request.NativeID), nil
		}
		target3 = subject4.OkVal
		var desired3 domain.GpuCompatSpec
		subject5 := DecodeDesiredGpuCompat(request.DesiredProperties)
		if subject5.Tag == lisette.ResultErr {
			return UpdateFailure(subject5.ErrVal, request.NativeID), nil
		}
		desired3 = subject5.OkVal
		subject6 := p.app.UpdateGpuCompat(ctx, target3, request.NativeID, desired3)
		if subject6.Tag == lisette.ResultOk {
			return UpdateResult(subject6.OkVal, EncodeProperties), nil
		}
		return UpdateFailure(subject6.ErrVal, request.NativeID), nil
	}
	return UpdateFailure(domain.Fail(domain.MakeErrorKindNotUpdatable(), "unsupported resource type: "+request.ResourceType), request.NativeID), nil
}

func (p *Plugin) Delete(ctx context.Context, request *resource.DeleteRequest) (*resource.DeleteResult, error) {
	observed := Begin(ctx, "delete", request.ResourceType)
	deleted, err := p.delete(ctx, request)
	if err != nil {
		return nil, err
	}
	raw := deleted.ProgressResult
	option := lisette.OptionFromNilable[*resource.ProgressResult](raw, raw == nil)
	outcome := OutcomeFromProgress(option)
	LogOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return deleted, nil
}

func (p *Plugin) delete(ctx context.Context, request *resource.DeleteRequest) (*resource.DeleteResult, error) {
	if request.ResourceType == TypeCluster {
		var target2 domain.TargetConfig
		subject := ParseTarget(request.TargetConfig)
		if subject.Tag == lisette.ResultErr {
			return DeleteFailure(subject.ErrVal, request.NativeID), nil
		}
		target2 = subject.OkVal
		subject2 := p.app.DeleteCluster(ctx, target2, request.NativeID)
		if subject2.Tag == lisette.ResultOk {
			return DeleteResult(subject2.OkVal), nil
		}
		return DeleteFailure(subject2.ErrVal, request.NativeID), nil
	} else if request.ResourceType == TypeNode {
		var outcome application.DeleteOutcome
		subject3 := p.app.DeleteNode(request.NativeID)
		if subject3.Tag == lisette.ResultErr {
			return DeleteFailure(subject3.ErrVal, request.NativeID), nil
		}
		outcome = subject3.OkVal
		return DeleteResult(outcome), nil
	} else if request.ResourceType == TypeGpuCompat {
		target := ParseTargetOrDefault(request.TargetConfig)
		subject4 := p.app.DeleteGpuCompat(ctx, target, request.NativeID)
		if subject4.Tag == lisette.ResultOk {
			return DeleteResult(subject4.OkVal), nil
		}
		return DeleteFailure(subject4.ErrVal, request.NativeID), nil
	} else if request.ResourceType == TypeImage {
		var outcome3 application.DeleteOutcome
		subject5 := p.app.DeleteImage(request.NativeID)
		if subject5.Tag == lisette.ResultErr {
			return DeleteFailure(subject5.ErrVal, request.NativeID), nil
		}
		outcome3 = subject5.OkVal
		return DeleteResult(outcome3), nil
	} else if request.ResourceType == TypeVerification {
		var outcome4 application.DeleteOutcome
		subject6 := p.app.DeleteVerification(request.NativeID)
		if subject6.Tag == lisette.ResultErr {
			return DeleteFailure(subject6.ErrVal, request.NativeID), nil
		}
		outcome4 = subject6.OkVal
		return DeleteResult(outcome4), nil
	} else if request.ResourceType == TypeResume {
		var outcome5 application.DeleteOutcome
		subject7 := p.app.DeleteResume(request.NativeID)
		if subject7.Tag == lisette.ResultErr {
			return DeleteFailure(subject7.ErrVal, request.NativeID), nil
		}
		outcome5 = subject7.OkVal
		return DeleteResult(outcome5), nil
	}
	return DeleteFailure(unsupported(request.ResourceType), request.NativeID), nil
}

func (p *Plugin) Status(ctx context.Context, request *resource.StatusRequest) (*resource.StatusResult, error) {
	observed := Begin(ctx, "status", request.ResourceType)
	status, err := p.status(ctx, request)
	if err != nil {
		return nil, err
	}
	raw := status.ProgressResult
	option := lisette.OptionFromNilable[*resource.ProgressResult](raw, raw == nil)
	outcome := OutcomeFromProgress(option)
	LogStatusOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return status, nil
}

func (p *Plugin) status(ctx context.Context, request *resource.StatusRequest) (*resource.StatusResult, error) {
	if request.ResourceType == TypeCluster || request.ResourceType == TypeResume {
		var target domain.TargetConfig
		subject := ParseTarget(request.TargetConfig)
		if subject.Tag == lisette.ResultErr {
			return StatusResult(application.StatusOutcome{
				Tag:     application.StatusOutcomeFailure,
				Failure: subject.ErrVal,
			}, *request, EncodeProperties), nil
		}
		target = subject.OkVal
		var outcome application.StatusOutcome
		if request.ResourceType == TypeResume {
			outcome = p.app.CheckResumeStatus(ctx, target, request.RequestID, request.NativeID)
		} else {
			outcome = p.app.CheckStatus(ctx, target, request.RequestID, request.NativeID)
		}
		return StatusResult(outcome, *request, EncodeProperties), nil
	}
	return StatusResult(application.StatusOutcome{
		Tag:     application.StatusOutcomeFailure,
		Failure: unsupported(request.ResourceType),
	}, *request, EncodeProperties), nil
}

func (p *Plugin) List(ctx context.Context, request *resource.ListRequest) (*resource.ListResult, error) {
	observed := Begin(ctx, "list", request.ResourceType)
	subject := p.list(ctx, request)
	if subject.Tag == lisette.ResultOk {
		listed := subject.OkVal
		outcome := OutcomeFromList(lisette.MakeResultOk[*resource.ListResult, domain.Failure](listed))
		LogOutcome(ctx, observed, outcome)
		RecordMetrics(ctx, observed, outcome)
		return listed, nil
	}
	failure := subject.ErrVal
	outcome := OutcomeFromList(lisette.MakeResultErr[*resource.ListResult, domain.Failure](failure))
	LogOutcome(ctx, observed, outcome)
	RecordMetrics(ctx, observed, outcome)
	return nil, failure
}

func (p *Plugin) list(ctx context.Context, request *resource.ListRequest) lisette.Result[*resource.ListResult, domain.Failure] {
	if request.ResourceType == TypeCluster {
		check := ParseTarget(request.TargetConfig)
		if check.Tag != lisette.ResultOk {
			return lisette.MakeResultErr[*resource.ListResult, domain.Failure](check.ErrVal)
		}
		target := check.OkVal
		return lisette.ResultMap(p.app.ListClusters(ctx, target), ListResult)
	} else if request.ResourceType == TypeNode {
		check2 := ParseTarget(request.TargetConfig)
		if check2.Tag != lisette.ResultOk {
			return lisette.MakeResultErr[*resource.ListResult, domain.Failure](check2.ErrVal)
		}
		target := check2.OkVal
		var cluster string
		if properties := request.AdditionalProperties; properties != nil {
			cluster = lisette.MapGet(properties, "clusterName").OrElse(func() lisette.Option[string] {
				return lisette.MapGet(properties, "cluster")
			}).UnwrapOr("")
		} else {
			cluster = ""
		}
		return lisette.ResultMap(p.app.ListNodes(ctx, target, cluster), ListResult)
	}
	return lisette.MakeResultOk[*resource.ListResult, domain.Failure](ListResult([]string{}))
}
