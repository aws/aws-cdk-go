package interfacesawscloudextensions

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudextensions/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a ProfileEntry.
type IProfileEntryRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a ProfileEntry resource.
	ProfileEntryRef() *ProfileEntryReference
}

// The jsii proxy for IProfileEntryRef
type jsiiProxy_IProfileEntryRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IProfileEntryRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IProfileEntryRef) ProfileEntryRef() *ProfileEntryReference {
	var returns *ProfileEntryReference
	_jsii_.Get(
		j,
		"profileEntryRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IProfileEntryRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IProfileEntryRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

