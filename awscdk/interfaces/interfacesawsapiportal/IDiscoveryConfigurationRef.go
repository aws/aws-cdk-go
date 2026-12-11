package interfacesawsapiportal

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsapiportal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a DiscoveryConfiguration.
type IDiscoveryConfigurationRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a DiscoveryConfiguration resource.
	DiscoveryConfigurationRef() *DiscoveryConfigurationReference
}

// The jsii proxy for IDiscoveryConfigurationRef
type jsiiProxy_IDiscoveryConfigurationRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IDiscoveryConfigurationRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDiscoveryConfigurationRef) DiscoveryConfigurationRef() *DiscoveryConfigurationReference {
	var returns *DiscoveryConfigurationReference
	_jsii_.Get(
		j,
		"discoveryConfigurationRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDiscoveryConfigurationRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDiscoveryConfigurationRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

