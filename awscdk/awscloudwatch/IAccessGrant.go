package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni access grant.
type IAccessGrant interface {
	interfacesawscloudwatch.IAccessGrantRef
	awscdk.IResource
	// The ID of the account that owns the access grant.
	AccessGrantAccountId() *string
	// The ARN of the access grant.
	AccessGrantArn() *string
	// The time the access grant was created.
	//
	// Throws for a referenced access grant.
	AccessGrantCreatedAt() *string
	// The principal that created the access grant.
	//
	// Throws for a referenced access grant.
	AccessGrantCreatedBy() *string
	// The ID of the access grant.
	AccessGrantId() *string
	// Who manages the access grant: `CUSTOMER_MANAGED` for a grant defined in a template, `SERVICE_MANAGED` for one the service created.
	//
	// Throws for a referenced access grant.
	AccessGrantType() *string
	// The time the access grant was last updated.
	//
	// Throws for a referenced access grant.
	AccessGrantUpdatedAt() *string
}

// The jsii proxy for IAccessGrant
type jsiiProxy_IAccessGrant struct {
	internal.Type__interfacesawscloudwatchIAccessGrantRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IAccessGrant) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IAccessGrant) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IAccessGrant) AccessGrantAccountId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantAccountId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantCreatedBy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantCreatedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantType() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantType",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"accessGrantUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) AccessGrantRef() *interfacesawscloudwatch.AccessGrantReference {
	var returns *interfacesawscloudwatch.AccessGrantReference
	_jsii_.Get(
		j,
		"accessGrantRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IAccessGrant) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

