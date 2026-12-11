package interfacesawsroute53globalresolver

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsroute53globalresolver/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a CoreNetworkEndpoint.
type ICoreNetworkEndpointRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a CoreNetworkEndpoint resource.
	CoreNetworkEndpointRef() *CoreNetworkEndpointReference
}

// The jsii proxy for ICoreNetworkEndpointRef
type jsiiProxy_ICoreNetworkEndpointRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_ICoreNetworkEndpointRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ICoreNetworkEndpointRef) CoreNetworkEndpointRef() *CoreNetworkEndpointReference {
	var returns *CoreNetworkEndpointReference
	_jsii_.Get(
		j,
		"coreNetworkEndpointRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICoreNetworkEndpointRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICoreNetworkEndpointRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

