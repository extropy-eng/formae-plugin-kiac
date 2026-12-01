package domain

import "slices"

type GpuCompat struct {
	Id          string
	ClusterName string
	Namespace   string
	Enabled     bool
}

type GpuCompatState struct {
	Id          string
	ClusterName string
	Namespace   string
}

type GpuCompatSpec struct {
	Id                string
	ClusterName       string
	Namespace         string
	Enabled           bool
	RotateCertificate bool
}

type Image struct {
	Id          string
	ClusterName string
	Image       string
}

type ImageSpec struct {
	Id          string
	ClusterName string
	Image       string
}

type Check struct {
	Id     string
	Name   string
	Status string
	Detail string
}

type Verification struct {
	ClusterName string
	Healthy     bool
	CheckedAt   string
	Duration    string
	Checks      []Check
}

func (v Verification) Equals(other Verification) bool {
	return v.ClusterName == other.ClusterName && v.Healthy == other.Healthy && v.CheckedAt == other.CheckedAt && v.Duration == other.Duration && slices.Equal(v.Checks, other.Checks)
}

type VerificationSpec struct {
	ClusterName string
}

type Resume struct {
	Id          string
	ClusterName string
	Nonce       string
}

type ResumeSpec struct {
	Id          string
	ClusterName string
	Nonce       string
}
