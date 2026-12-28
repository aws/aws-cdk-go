package interfacesawsbackupexternal

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsbackupexternal/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a ResourceTarget.
type IResourceTargetRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a ResourceTarget resource.
	ResourceTargetRef() *ResourceTargetReference
}

// The jsii proxy for IResourceTargetRef
type jsiiProxy_IResourceTargetRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IResourceTargetRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IResourceTargetRef) ResourceTargetRef() *ResourceTargetReference {
	var returns *ResourceTargetReference
	_jsii_.Get(
		j,
		"resourceTargetRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IResourceTargetRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IResourceTargetRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

