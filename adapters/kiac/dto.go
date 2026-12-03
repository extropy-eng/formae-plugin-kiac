package kiac

import (
	"slices"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
)

type KiacNode struct {
	Name    string `json:"name"`
	State   string `json:"state"`
	Ip      string `json:"ip"`
	Image   string `json:"image"`
	Created string `json:"created"`
}

type KiacCluster struct {
	Name         string     `json:"name"`
	Status       string     `json:"status"`
	RunningNodes int        `json:"runningNodes"`
	TotalNodes   int        `json:"totalNodes"`
	K8sVersion   string     `json:"k8sVersion"`
	Created      string     `json:"created"`
	Nodes        []KiacNode `json:"nodes"`
}

func (k KiacCluster) Equals(other KiacCluster) bool {
	return k.Name == other.Name && k.Status == other.Status && k.RunningNodes == other.RunningNodes && k.TotalNodes == other.TotalNodes && k.K8sVersion == other.K8sVersion && k.Created == other.Created && slices.Equal(k.Nodes, other.Nodes)
}

func (k KiacCluster) ToDomain() domain.Cluster {
	result := make([]domain.Node, len(k.Nodes))
	for i, node := range k.Nodes {
		result[i] = domain.Node{
			Name:    node.Name,
			State:   node.State,
			Ip:      node.Ip,
			Image:   node.Image,
			Created: node.Created,
		}
	}
	return domain.Cluster{
		Name:         k.Name,
		Status:       k.Status,
		RunningNodes: k.RunningNodes,
		TotalNodes:   k.TotalNodes,
		K8sVersion:   k.K8sVersion,
		Created:      k.Created,
		Nodes:        result,
	}
}

type CheckRaw struct {
	Id     string `json:"id"`
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail"`
}

type VerificationRaw struct {
	Healthy   bool       `json:"healthy"`
	CheckedAt string     `json:"checkedAt"`
	Duration  string     `json:"duration"`
	Checks    []CheckRaw `json:"checks"`
}

func (v VerificationRaw) Equals(other VerificationRaw) bool {
	return v.Healthy == other.Healthy && v.CheckedAt == other.CheckedAt && v.Duration == other.Duration && slices.Equal(v.Checks, other.Checks)
}

func (v VerificationRaw) ToDomain(clusterName string) domain.Verification {
	result := make([]domain.Check, len(v.Checks))
	for i, check := range v.Checks {
		result[i] = domain.Check{
			Id:     check.Id,
			Name:   check.Name,
			Status: check.Status,
			Detail: check.Detail,
		}
	}
	return domain.Verification{
		ClusterName: clusterName,
		Healthy:     v.Healthy,
		CheckedAt:   v.CheckedAt,
		Duration:    v.Duration,
		Checks:      result,
	}
}
