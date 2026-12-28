package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni organization access grant.
type IDomainAccessGrantForOrganization interface {
	interfacesawscloudwatch.IDomainAccessGrantForOrganizationRef
	awscdk.IResource
	// The ARN of the organization access grant.
	DomainAccessGrantForOrganizationArn() *string
	// The time the organization access grant was created.
	//
	// Throws for a referenced organization access grant.
	DomainAccessGrantForOrganizationCreatedAt() *string
	// The principal that created the organization access grant.
	//
	// Throws for a referenced organization access grant.
	DomainAccessGrantForOrganizationCreatedBy() *string
	// The ID of the organization access grant.
	DomainAccessGrantForOrganizationId() *string
	// Who manages the organization access grant: `CUSTOMER_MANAGED` for a grant defined in a template, `SERVICE_MANAGED` for one the service created.
	//
	// Throws for a referenced organization access grant.
	DomainAccessGrantForOrganizationType() *string
	// The time the organization access grant was last updated.
	//
	// Throws for a referenced organization access grant.
	DomainAccessGrantForOrganizationUpdatedAt() *string
}

// The jsii proxy for IDomainAccessGrantForOrganization
type jsiiProxy_IDomainAccessGrantForOrganization struct {
	internal.Type__interfacesawscloudwatchIDomainAccessGrantForOrganizationRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IDomainAccessGrantForOrganization) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IDomainAccessGrantForOrganization) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationCreatedBy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationCreatedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) DomainAccessGrantForOrganizationRef() *interfacesawscloudwatch.DomainAccessGrantForOrganizationReference {
	var returns *interfacesawscloudwatch.DomainAccessGrantForOrganizationReference
	_jsii_.Get(
		j,
		"domainAccessGrantForOrganizationRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainAccessGrantForOrganization) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

