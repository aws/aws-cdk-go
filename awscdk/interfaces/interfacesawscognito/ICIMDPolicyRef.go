package interfacesawscognito

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscognito/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a CIMDPolicy.
type ICIMDPolicyRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a CIMDPolicy resource.
	CimdPolicyRef() *CIMDPolicyReference
}

// The jsii proxy for ICIMDPolicyRef
type jsiiProxy_ICIMDPolicyRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_ICIMDPolicyRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ICIMDPolicyRef) CimdPolicyRef() *CIMDPolicyReference {
	var returns *CIMDPolicyReference
	_jsii_.Get(
		j,
		"cimdPolicyRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICIMDPolicyRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICIMDPolicyRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

