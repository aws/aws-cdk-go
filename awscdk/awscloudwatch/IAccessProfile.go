package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni access profile.
type IAccessProfile interface {
	interfacesawscloudwatch.IAccessProfileRef
	awscdk.IResource
	// Give this access profile a permission in its space.
	//
	// Defines an `AccessGrant` whose principal is this profile, as a child of this construct.
	AddAccessGrant(id *string, options *AccessProfileGrantOptions) AccessGrant
	// The ARN of the access profile.
	AccessProfileArn() *string
	// Whether the identity that CloudFormation reads the access profile with can assume it: `ALLOWED` or `DENIED`.
	//
	// Throws for a referenced access profile.
	AccessProfileAssumeStatus() *string
	// The time the access profile was created.
	//
	// Throws for a referenced access profile.
	AccessProfileCreatedAt() *string
	// The ID of the access profile.
	AccessProfileId() *string
	// Who manages the access profile: `CUSTOMER_MANAGED` for a profile defined in a template, `SERVICE_MANAGED` for one the service created.
	//
	// Throws for a referenced access profile.
	AccessProfileType() *string
	// The time the access profile was last updated.
	//
	// Throws for a referenced access profile.
	AccessProfileUpdatedAt() *string
	// The space that the access profile belongs to.
	Space() interfacesawscloudwatch.ISpaceRef
}

// The jsii proxy for IAccessProfile
type jsiiProxy_IAccessProfile struct {
	internal.Type__interfacesawscloudwatchIAccessProfileRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IAccessProfile) AddAccessGrant(id *string, options *AccessProfileGrantOptions) AccessGrant {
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

func (i *jsiiProxy_IAccessProfile) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IAccessProfile) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IAccessProfile) AccessProfileArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileAssumeStatus() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileAssumeStatus",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessProfileUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) Space() interfacesawscloudwatch.ISpaceRef {
	var returns interfacesawscloudwatch.ISpaceRef
	_jsii_.Get(
		j,
		"space",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) AccessProfileRef() *interfacesawscloudwatch.AccessProfileReference {
	var returns *interfacesawscloudwatch.AccessProfileReference
	_jsii_.Get(
		j,
		"accessProfileRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessProfile) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

