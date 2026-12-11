package interfacesawsapiportal

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a DiscoveryEnablement.
type IDiscoveryEnablementRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a DiscoveryEnablement resource.
	DiscoveryEnablementRef() *DiscoveryEnablementReference
}

// The jsii proxy for IDiscoveryEnablementRef
type jsiiProxy_IDiscoveryEnablementRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IDiscoveryEnablementRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDiscoveryEnablementRef) DiscoveryEnablementRef() *DiscoveryEnablementReference {
	var returns *DiscoveryEnablementReference
	_jsii_.Get(
		j,
		"discoveryEnablementRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDiscoveryEnablementRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDiscoveryEnablementRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

