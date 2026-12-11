package interfacesawscredentialbroker

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscredentialbroker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a CredentialProvider.
type ICredentialProviderRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a CredentialProvider resource.
	CredentialProviderRef() *CredentialProviderReference
}

// The jsii proxy for ICredentialProviderRef
type jsiiProxy_ICredentialProviderRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_ICredentialProviderRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ICredentialProviderRef) CredentialProviderRef() *CredentialProviderReference {
	var returns *CredentialProviderReference
	_jsii_.Get(
		j,
		"credentialProviderRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICredentialProviderRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ICredentialProviderRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

