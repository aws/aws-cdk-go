package interfacesawsapiportal

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a ManagedApi.
type IManagedApiRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a ManagedApi resource.
	ManagedApiRef() *ManagedApiReference
}

// The jsii proxy for IManagedApiRef
type jsiiProxy_IManagedApiRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IManagedApiRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
	args := []interface{}{}
	for _, a := range mixins {
		args = append(args, a)
	}

	var returns constructs.IConstruct

	_jsii_.Invoke(
		i,
		"with",
		args,
		&returns,
	)

	return returns
}

func (j *jsiiProxy_IManagedApiRef) ManagedApiRef() *ManagedApiReference {
	var returns *ManagedApiReference
	_jsii_.Get(
		j,
		"managedApiRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IManagedApiRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IManagedApiRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

