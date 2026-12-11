package interfacesawssagemaker

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a InferenceRouter.
type IInferenceRouterRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a InferenceRouter resource.
	InferenceRouterRef() *InferenceRouterReference
}

// The jsii proxy for IInferenceRouterRef
type jsiiProxy_IInferenceRouterRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IInferenceRouterRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IInferenceRouterRef) InferenceRouterRef() *InferenceRouterReference {
	var returns *InferenceRouterReference
	_jsii_.Get(
		j,
		"inferenceRouterRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IInferenceRouterRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IInferenceRouterRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

