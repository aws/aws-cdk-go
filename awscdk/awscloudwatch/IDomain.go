package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni domain.
type IDomain interface {
	interfacesawscloudwatch.IDomainRef
	awscdk.IResource
	// The ARN of the domain.
	//
	// Throws for a domain referenced by ID alone, whose ARN is not known.
	DomainArn() *string
	// The URL of the domain, based on its ID, for example `https://d-abc456.cloudwatch-omni.global.app.aws`.
	//
	// Undefined for a referenced domain.
	DomainEndpointUrl() *string
	// The ID of the domain, for example `d-abc456`.
	DomainId() *string
}

// The jsii proxy for IDomain
type jsiiProxy_IDomain struct {
	internal.Type__interfacesawscloudwatchIDomainRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IDomain) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IDomain) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDomain) DomainArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) DomainEndpointUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainEndpointUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) DomainId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) DomainRef() *interfacesawscloudwatch.DomainReference {
	var returns *interfacesawscloudwatch.DomainReference
	_jsii_.Get(
		j,
		"domainRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomain) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

