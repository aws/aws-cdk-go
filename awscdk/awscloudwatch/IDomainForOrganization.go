package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni organization domain.
type IDomainForOrganization interface {
	interfacesawscloudwatch.IDomainForOrganizationRef
	awscdk.IResource
	// Gives a principal administrative access to this organization domain, with an organization access grant defined as a child of the domain.
	AddAccessGrant(id *string, options *DomainAccessGrantForOrganizationOptions) DomainAccessGrantForOrganization
	// The role that CloudWatch Omni assumes to manage the organization domain.
	//
	// Undefined for a referenced organization domain.
	DomainAccessRole() awsiam.IRole
	// The ARN of the organization domain.
	//
	// Throws for an organization domain referenced by ID alone, whose ARN is not known.
	DomainForOrganizationArn() *string
	// The time the organization domain was created.
	//
	// Throws for a referenced organization domain.
	DomainForOrganizationCreatedAt() *string
	// The URLs of the organization domain based on its name.
	//
	// Throws for a referenced organization domain.
	DomainForOrganizationCustomEndpointUrls() *[]*string
	// The URL of the organization domain, based on its ID, for example `https://d-abc456.cloudwatch-omni.global.app.aws`.
	//
	// Undefined for a referenced organization domain.
	DomainForOrganizationEndpointUrl() *string
	// The ID of the organization domain, for example `d-abc456`.
	DomainForOrganizationId() *string
	// The ARN of the IAM Identity Center application of the organization domain.
	//
	// Only an organization domain that uses `IdentityProvider.IDC` has one. Throws for a referenced
	// organization domain.
	DomainForOrganizationIdentityCenterApplicationArn() *string
	// The ID of the organization that owns the organization domain.
	//
	// Throws for a referenced organization domain.
	DomainForOrganizationOrganizationId() *string
	// The ID of the management account that owns the organization domain.
	//
	// Throws for an organization domain referenced by ID alone.
	DomainForOrganizationOwnerAccountId() *string
	// The Region the organization domain was created in.
	//
	// Throws for an organization domain referenced by ID alone.
	DomainForOrganizationRegion() *string
	// The status of the organization domain, for example `ACTIVE`.
	//
	// Throws for a referenced organization domain.
	DomainForOrganizationStatus() *string
	// The time the organization domain was last updated.
	//
	// Throws for a referenced organization domain.
	DomainForOrganizationUpdatedAt() *string
}

// The jsii proxy for IDomainForOrganization
type jsiiProxy_IDomainForOrganization struct {
	internal.Type__interfacesawscloudwatchIDomainForOrganizationRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IDomainForOrganization) AddAccessGrant(id *string, options *DomainAccessGrantForOrganizationOptions) DomainAccessGrantForOrganization {
	if err := i.validateAddAccessGrantParameters(id, options); err != nil {
		panic(err)
	}
	var returns DomainAccessGrantForOrganization

	_jsii_.Invoke(
		i,
		"addAccessGrant",
		[]interface{}{id, options},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_IDomainForOrganization) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IDomainForOrganization) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDomainForOrganization) DomainAccessRole() awsiam.IRole {
	var returns awsiam.IRole
	_jsii_.Get(
		j,
		"domainAccessRole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationCustomEndpointUrls() *[]*string {
	var returns *[]*string
	_jsii_.Get(
		j,
		"domainForOrganizationCustomEndpointUrls",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationEndpointUrl() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationEndpointUrl",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationIdentityCenterApplicationArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationIdentityCenterApplicationArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationOrganizationId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationOrganizationId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationOwnerAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationOwnerAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainForOrganizationUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) DomainForOrganizationRef() *interfacesawscloudwatch.DomainForOrganizationReference {
	var returns *interfacesawscloudwatch.DomainForOrganizationReference
	_jsii_.Get(
		j,
		"domainForOrganizationRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDomainForOrganization) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

