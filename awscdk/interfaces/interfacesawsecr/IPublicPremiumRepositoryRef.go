package interfacesawsecr

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsecr/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Indicates that this resource can be referenced as a PublicPremiumRepository.
type IPublicPremiumRepositoryRef interface {
	constructs.IConstruct
	interfaces.IEnvironmentAware
	// A reference to a PublicPremiumRepository resource.
	PublicPremiumRepositoryRef() *PublicPremiumRepositoryReference
}

// The jsii proxy for IPublicPremiumRepositoryRef
type jsiiProxy_IPublicPremiumRepositoryRef struct {
	internal.Type__constructsIConstruct
	internal.Type__interfacesIEnvironmentAware
}

func (i *jsiiProxy_IPublicPremiumRepositoryRef) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IPublicPremiumRepositoryRef) PublicPremiumRepositoryRef() *PublicPremiumRepositoryReference {
	var returns *PublicPremiumRepositoryReference
	_jsii_.Get(
		j,
		"publicPremiumRepositoryRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IPublicPremiumRepositoryRef) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IPublicPremiumRepositoryRef) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

