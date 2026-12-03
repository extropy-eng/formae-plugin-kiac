package application

import (
	"context"

	"github.com/extropy-eng/formae-plugin-kiac/domain"
	lisette "github.com/ivov/lisette/prelude"
)

func splitNode(spec domain.NodeSpec) lisette.Result[lisette.Tuple3[string, string, string], domain.Failure] {
	return domain.ResolveCompositeId(spec.Id, spec.ClusterName, spec.Name)
}

func (a *Application) ListNodes(ctx context.Context, target domain.TargetConfig, cluster string) lisette.Result[[]string, domain.Failure] {
	if cluster == "" {
		return lisette.MakeResultOk[[]string, domain.Failure]([]string{})
	}
	check := a.reader.FindCluster(ctx, target, cluster)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[[]string, domain.Failure](check.ErrVal)
	}
	subject := check.OkVal
	if subject.Tag == lisette.OptionSome {
		result := make([]string, len(subject.SomeVal.Nodes))
		for i, node := range subject.SomeVal.Nodes {
			result[i] = cluster + "/" + node.Name
		}
		return lisette.MakeResultOk[[]string, domain.Failure](result)
	}
	return lisette.MakeResultOk[[]string, domain.Failure]([]string{})
}

func (a *Application) DeleteNode(nativeId string) lisette.Result[DeleteOutcome, domain.Failure] {
	return lisette.MakeResultOk[DeleteOutcome, domain.Failure](DeleteOutcome{
		NativeId: nativeId,
		NoOp:     true,
	})
}

func (a *Application) UpdateNode(ctx context.Context, target domain.TargetConfig, nativeId string, prior, desired domain.NodeSpec) lisette.Result[UpdateOutcome, domain.Failure] {
	check := domain.ResolveCompositeId(nativeId, desired.ClusterName, desired.Name)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check.ErrVal)
	}
	clusterName := check.OkVal.First
	nodeName := check.OkVal.Second
	resolvedId := check.OkVal.Third
	if desired.State == "" || desired.State == prior.State {
		return lisette.MakeResultOk[UpdateOutcome, domain.Failure](UpdateOutcome{
			NativeId:   resolvedId,
			Properties: MakeResourcePropertiesNone(),
		})
	}
	power, ok := domain.NodePowerFor(desired.State)
	if !ok {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](domain.Fail(domain.MakeErrorKindInvalidRequest(), "state must be running or stopped"))
	}
	check2 := a.nodePower.SetNodePower(ctx, target, clusterName, nodeName, power)
	if check2.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check2.ErrVal)
	}
	check3 := a.reader.FindCluster(ctx, target, clusterName)
	if check3.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[UpdateOutcome, domain.Failure](check3.ErrVal)
	}
	properties := lisette.OptionMapOr(check3.OkVal, MakeResourcePropertiesNone(), func(parent domain.Cluster) ResourceProperties {
		result := lisette.MakeOptionNone[domain.Node]()
		for _, node := range parent.Nodes {
			if node.Name == nodeName {
				result = lisette.MakeOptionSome[domain.Node](node)
				break
			}
		}
		return lisette.OptionMapOr(result, MakeResourcePropertiesNone(), func(node domain.Node) ResourceProperties {
			return ResourceProperties{
				Tag:         ResourcePropertiesNode,
				NodeCluster: clusterName,
				Node:        node,
			}
		})
	})
	return lisette.MakeResultOk[UpdateOutcome, domain.Failure](UpdateOutcome{
		NativeId:   resolvedId,
		Properties: properties,
	})
}

func (a *Application) ReadNode(ctx context.Context, target domain.TargetConfig, nativeId string) lisette.Result[ResourceProperties, domain.Failure] {
	clusterName, nodeName := domain.SplitId(nativeId)
	var parent domain.Cluster
	check := a.reader.FindCluster(ctx, target, clusterName)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](check.ErrVal)
	}
	subject := check.OkVal
	if subject.Tag == lisette.OptionNone {
		return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "cluster not found: "+clusterName))
	}
	parent = subject.SomeVal
	var node domain.Node
	found := false
	for _, node2 := range parent.Nodes {
		if node2.Name == nodeName {
			node = node2
			found = true
			break
		}
	}
	if found {
		return lisette.MakeResultOk[ResourceProperties, domain.Failure](ResourceProperties{
			Tag:         ResourcePropertiesNode,
			NodeCluster: clusterName,
			Node:        node,
		})
	}
	return lisette.MakeResultErr[ResourceProperties, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "node not found: "+clusterName+"/"+nodeName))
}

func (a *Application) CreateNode(ctx context.Context, target domain.TargetConfig, spec domain.NodeSpec) lisette.Result[CreateOutcome, domain.Failure] {
	check := splitNode(spec)
	if check.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check.ErrVal)
	}
	clusterName := check.OkVal.First
	nodeName := check.OkVal.Second
	nativeId := check.OkVal.Third
	var parent domain.Cluster
	check2 := a.reader.FindCluster(ctx, target, clusterName)
	if check2.Tag != lisette.ResultOk {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](check2.ErrVal)
	}
	subject := check2.OkVal
	if subject.Tag == lisette.OptionNone {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](domain.Fail(domain.MakeErrorKindDependencyFailure(), "parent cluster not found: "+clusterName))
	}
	parent = subject.SomeVal
	var node domain.Node
	found := false
	for _, node2 := range parent.Nodes {
		if node2.Name == nodeName {
			node = node2
			found = true
			break
		}
	}
	if !found {
		return lisette.MakeResultErr[CreateOutcome, domain.Failure](domain.Fail(domain.MakeErrorKindNotFound(), "node not found: "+clusterName+"/"+nodeName))
	}
	return lisette.MakeResultOk[CreateOutcome, domain.Failure](CreateOutcome{
		NativeId:  nativeId,
		RequestId: nativeId,
		Status:    MakeCreateStatusSuccess(),
		Message:   "",
		Properties: ResourceProperties{
			Tag:         ResourcePropertiesNode,
			NodeCluster: clusterName,
			Node:        node,
		},
	})
}
