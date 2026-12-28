package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawskms"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni space.
type ISpace interface {
	awscdk.IResource
	interfacesawscloudwatch.ISpaceRef
	// Gives a principal a permission in this space, with an access grant defined as a child of the space.
	//
	// Throws when the domain ID of the space is not known, as for a space referenced with `Space.fromSpaceArn()`,
	// unless `options.domain` gives it.
	AddAccessGrant(id *string, options *AccessGrantOptions) AccessGrant
	// Add a dashboard to this space.
	AddOmniDashboard(id *string, options *OmniDashboardOptions) OmniDashboard
	// The role that CloudWatch Omni assumes for the space's data access.
	//
	// Undefined for a referenced space.
	DataAccessRole() awsiam.IRole
	// The ID of the domain that contains the space.
	//
	// Undefined when it is not known, for a space referenced by ARN or without a `domainId`.
	DomainId() *string
	// The customer managed key of the space.
	//
	// Undefined for an AWS owned key, or when it is not given on a referenced space.
	EncryptionKey() interfacesawskms.IKeyRef
	// The ARN of the space.
	SpaceArn() *string
	// The time the space was created.
	//
	// Throws for a referenced space.
	SpaceCreatedAt() *string
	// The ID of the space.
	SpaceId() *string
	// The ID of the account that owns the space.
	SpaceOwnerAccountId() *string
	// The Region of the space.
	SpaceRegion() *string
	// The status of the space, for example `ACTIVE`.
	//
	// Throws for a referenced space.
	SpaceStatus() *string
	// The time the space was last updated.
	//
	// Throws for a referenced space.
	SpaceUpdatedAt() *string
}

// The jsii proxy for ISpace
type jsiiProxy_ISpace struct {
	internal.Type__awscdkIResource
	internal.Type__interfacesawscloudwatchISpaceRef
}

func (i *jsiiProxy_ISpace) AddAccessGrant(id *string, options *AccessGrantOptions) AccessGrant {
	if err := i.validateAddAccessGrantParameters(id, options); err != nil {
		panic(err)
	}
	var returns AccessGrant

	_jsii_.Invoke(
		i,
		"addAccessGrant",
		[]interface{}{id, options},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_ISpace) AddOmniDashboard(id *string, options *OmniDashboardOptions) OmniDashboard {
	if err := i.validateAddOmniDashboardParameters(id, options); err != nil {
		panic(err)
	}
	var returns OmniDashboard

	_jsii_.Invoke(
		i,
		"addOmniDashboard",
		[]interface{}{id, options},
		&returns,
	)

	return returns
}

func (i *jsiiProxy_ISpace) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_ISpace) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_ISpace) DataAccessRole() awsiam.IRole {
	var returns awsiam.IRole
	_jsii_.Get(
		j,
		"dataAccessRole",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) DomainId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"domainId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) EncryptionKey() interfacesawskms.IKeyRef {
	var returns interfacesawskms.IKeyRef
	_jsii_.Get(
		j,
		"encryptionKey",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceOwnerAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceOwnerAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceRegion() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceRegion",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"spaceUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) SpaceRef() *interfacesawscloudwatch.SpaceReference {
	var returns *interfacesawscloudwatch.SpaceReference
	_jsii_.Get(
		j,
		"spaceRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_ISpace) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

