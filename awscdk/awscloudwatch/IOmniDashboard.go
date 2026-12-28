package awscloudwatch

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awscloudwatch/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawscloudwatch"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch Omni dashboard.
type IOmniDashboard interface {
	interfacesawscloudwatch.IOmniDashboardRef
	awscdk.IResource
	// The ARN of the dashboard.
	OmniDashboardArn() *string
	// The time the dashboard was created.
	//
	// Throws for a referenced dashboard.
	OmniDashboardCreatedAt() *string
	// The principal that created the dashboard.
	//
	// Throws for a referenced dashboard.
	OmniDashboardCreatedBy() *string
	// The ID of the dashboard.
	OmniDashboardId() *string
	// The time the dashboard was last updated.
	//
	// Throws for a referenced dashboard.
	OmniDashboardUpdatedAt() *string
	// The space that contains the dashboard.
	//
	// Undefined for a dashboard referenced by ARN.
	Space() interfacesawscloudwatch.ISpaceRef
}

// The jsii proxy for IOmniDashboard
type jsiiProxy_IOmniDashboard struct {
	internal.Type__interfacesawscloudwatchIOmniDashboardRef
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IOmniDashboard) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IOmniDashboard) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IOmniDashboard) OmniDashboardArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"omniDashboardArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) OmniDashboardCreatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"omniDashboardCreatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) OmniDashboardCreatedBy() *string {
	var returns *string
	_jsii_.Get(
		j,
		"omniDashboardCreatedBy",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) OmniDashboardId() *string {
	var returns *string
	_jsii_.Get(
		j,
		"omniDashboardId",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) OmniDashboardUpdatedAt() *string {
	var returns *string
	_jsii_.Get(
		j,
		"omniDashboardUpdatedAt",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) Space() interfacesawscloudwatch.ISpaceRef {
	var returns interfacesawscloudwatch.ISpaceRef
	_jsii_.Get(
		j,
		"space",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) OmniDashboardRef() *interfacesawscloudwatch.OmniDashboardReference {
	var returns *interfacesawscloudwatch.OmniDashboardReference
	_jsii_.Get(
		j,
		"omniDashboardRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IOmniDashboard) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

