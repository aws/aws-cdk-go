package interfacesawscredentialbroker

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscredentialbroker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a CredentialProviderPool.
type ICredentialProviderPoolRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a CredentialProviderPool resource.
	CredentialProviderPoolRef() *CredentialProviderPoolReference
}

// The jsii proxy for ICredentialProviderPoolRef
type jsiiProxy_ICredentialProviderPoolRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_ICredentialProviderPoolRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ICredentialProviderPoolRef) CredentialProviderPoolRef() *CredentialProviderPoolReference {
	var returns *CredentialProviderPoolReference
	_jsii_.Get(
		j,
		"credentialProviderPoolRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICredentialProviderPoolRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICredentialProviderPoolRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

