package application

import "github.com/extropy-eng/formae-plugin-kiac/domain"

func MakeCreateStatusSuccess() CreateStatus {
	return CreateStatus{Tag: CreateStatusSuccess}
}

func MakeCreateStatusInProgress() CreateStatus {
	return CreateStatus{Tag: CreateStatusInProgress}
}

func MakeStatusStateInProgress() StatusState {
	return StatusState{Tag: StatusStateInProgress}
}

func MakeStatusStateSuccess() StatusState {
	return StatusState{Tag: StatusStateSuccess}
}

func MakeStatusStateFailure() StatusState {
	return StatusState{Tag: StatusStateFailure}
}

func MakeResourcePropertiesNone() ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesNone}
}

func MakeResourcePropertiesCluster(arg0 domain.Cluster) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesCluster, Cluster: arg0}
}

func MakeResourcePropertiesNode(arg0 string, arg1 domain.Node) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesNode, NodeCluster: arg0, Node: arg1}
}

func MakeResourcePropertiesGpuCompat(arg0 domain.GpuCompat) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesGpuCompat, GpuCompat: arg0}
}

func MakeResourcePropertiesGpuCompatState(arg0 domain.GpuCompatState) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesGpuCompatState, GpuCompatState: arg0}
}

func MakeResourcePropertiesImage(arg0 domain.Image) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesImage, Image: arg0}
}

func MakeResourcePropertiesVerification(arg0 domain.Verification) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesVerification, Verification: arg0}
}

func MakeResourcePropertiesResume(arg0 domain.Resume) ResourceProperties {
	return ResourceProperties{Tag: ResourcePropertiesResume, Resume: arg0}
}

func MakeStatusOutcomeInProgress(arg0 string, arg1 string) StatusOutcome {
	return StatusOutcome{Tag: StatusOutcomeInProgress, NativeId: arg0, Message: arg1}
}

func MakeStatusOutcomeSuccess(arg0 string, arg1 ResourceProperties) StatusOutcome {
	return StatusOutcome{Tag: StatusOutcomeSuccess, NativeId: arg0, Properties: arg1}
}

func MakeStatusOutcomeFailure(arg0 domain.Failure) StatusOutcome {
	return StatusOutcome{Tag: StatusOutcomeFailure, Failure: arg0}
}

type CreateStatusTag uint8

const (
	CreateStatusSuccess CreateStatusTag = iota
	CreateStatusInProgress
)

type CreateStatus struct {
	Tag CreateStatusTag
}

type StatusStateTag uint8

const (
	StatusStateInProgress StatusStateTag = iota
	StatusStateSuccess
	StatusStateFailure
)

type StatusState struct {
	Tag StatusStateTag
}

type ResourcePropertiesTag uint8

const (
	ResourcePropertiesNone ResourcePropertiesTag = iota
	ResourcePropertiesCluster
	ResourcePropertiesNode
	ResourcePropertiesGpuCompat
	ResourcePropertiesGpuCompatState
	ResourcePropertiesImage
	ResourcePropertiesVerification
	ResourcePropertiesResume
)

type ResourceProperties struct {
	Tag            ResourcePropertiesTag
	Cluster        domain.Cluster
	NodeCluster    string
	Node           domain.Node
	GpuCompat      domain.GpuCompat
	GpuCompatState domain.GpuCompatState
	Image          domain.Image
	Verification   domain.Verification
	Resume         domain.Resume
}

func (r ResourceProperties) Equals(other ResourceProperties) bool {
	if r.Tag != other.Tag {
		return false
	}
	switch r.Tag {
	case ResourcePropertiesCluster:
		return r.Cluster.Equals(other.Cluster)
	case ResourcePropertiesNode:
		return r.NodeCluster == other.NodeCluster && r.Node == other.Node
	case ResourcePropertiesGpuCompat:
		return r.GpuCompat == other.GpuCompat
	case ResourcePropertiesGpuCompatState:
		return r.GpuCompatState == other.GpuCompatState
	case ResourcePropertiesImage:
		return r.Image == other.Image
	case ResourcePropertiesVerification:
		return r.Verification.Equals(other.Verification)
	case ResourcePropertiesResume:
		return r.Resume == other.Resume
	default:
		return true
	}
}

type CreateOutcome struct {
	NativeId   string
	RequestId  string
	Status     CreateStatus
	Message    string
	Properties ResourceProperties
}

func (c CreateOutcome) Equals(other CreateOutcome) bool {
	return c.NativeId == other.NativeId && c.RequestId == other.RequestId && c.Status == other.Status && c.Message == other.Message && c.Properties.Equals(other.Properties)
}

type UpdateOutcome struct {
	NativeId   string
	Properties ResourceProperties
}

func (u UpdateOutcome) Equals(other UpdateOutcome) bool {
	return u.NativeId == other.NativeId && u.Properties.Equals(other.Properties)
}

type DeleteOutcome struct {
	NativeId string
	NoOp     bool
}

type StatusOutcomeTag uint8

const (
	StatusOutcomeInProgress StatusOutcomeTag = iota
	StatusOutcomeSuccess
	StatusOutcomeFailure
)

type StatusOutcome struct {
	Tag        StatusOutcomeTag
	NativeId   string
	Message    string
	Properties ResourceProperties
	Failure    domain.Failure
}

func (s StatusOutcome) Equals(other StatusOutcome) bool {
	if s.Tag != other.Tag {
		return false
	}
	switch s.Tag {
	case StatusOutcomeInProgress:
		return s.NativeId == other.NativeId && s.Message == other.Message
	case StatusOutcomeSuccess:
		return s.NativeId == other.NativeId && s.Properties.Equals(other.Properties)
	case StatusOutcomeFailure:
		return s.Failure == other.Failure
	default:
		return true
	}
}
