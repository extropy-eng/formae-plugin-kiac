package application

import (
	"sync"

	"github.com/extropy-eng/formae-plugin-kiac/ports"
	lisette "github.com/ivov/lisette/prelude"
)

type Operation struct {
	Cluster string
	Handle  ports.OperationHandle
}

type OperationRegistry struct {
	operations map[string]Operation
	lock       sync.Mutex
}

func NewOperationRegistry() OperationRegistry {
	return OperationRegistry{
		operations: make(map[string]Operation),
		lock:       sync.Mutex{},
	}
}

func (o *OperationRegistry) Put(cluster string, handle ports.OperationHandle) {
	o.lock.Lock()
	o.operations[cluster] = Operation{
		Cluster: cluster,
		Handle:  handle,
	}
	o.lock.Unlock()
}

func (o *OperationRegistry) Get(id string) (Operation, bool) {
	o.lock.Lock()
	found := lisette.MapGet(o.operations, id)
	o.lock.Unlock()
	if found.Tag == lisette.OptionSome {
		return found.SomeVal, true
	}
	return Operation{}, false
}
