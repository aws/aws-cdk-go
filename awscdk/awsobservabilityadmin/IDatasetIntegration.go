package awsobservabilityadmin

import (
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsobservabilityadmin/internal"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsiam"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsobservabilityadmin"
	"github.com/aws/constructs-go/constructs/v10"
)

// A CloudWatch dataset integration, defined in this app or referenced.
type IDatasetIntegration interface {
	interfacesawsobservabilityadmin.IDatasetIntegrationRef
	awsiam.IGrantable
	awscdk.IResource
	// Adds a statement to the execution role's identity policy.
	//
	// Adds nothing when there is no role or the role cannot be modified.
	AddToRolePolicy(statement awsiam.PolicyStatement)
	// The ARN of the dataset integration.
	DatasetIntegrationArn() *string
	// The execution role that CloudWatch Logs assumes to forward logs and traces.
	//
	// Undefined for a referenced integration without a role.
	Role() interfacesawsiam.IRoleRef
}

// The jsii proxy for IDatasetIntegration
type jsiiProxy_IDatasetIntegration struct {
	internal.Type__interfacesawsobservabilityadminIDatasetIntegrationRef
	internal.Type__awsiamIGrantable
	internal.Type__awscdkIResource
}

func (i *jsiiProxy_IDatasetIntegration) AddToRolePolicy(statement awsiam.PolicyStatement) {
	if err := i.validateAddToRolePolicyParameters(statement); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"addToRolePolicy",
		[]interface{}{statement},
	)
}

func (i *jsiiProxy_IDatasetIntegration) ApplyRemovalPolicy(policy awscdk.RemovalPolicy) {
	if err := i.validateApplyRemovalPolicyParameters(policy); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		i,
		"applyRemovalPolicy",
		[]interface{}{policy},
	)
}

func (i *jsiiProxy_IDatasetIntegration) With(mixins ...constructs.IMixin) constructs.IConstruct {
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

func (j *jsiiProxy_IDatasetIntegration) DatasetIntegrationArn() *string {
	var returns *string
	_jsii_.Get(
		j,
		"datasetIntegrationArn",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) Role() interfacesawsiam.IRoleRef {
	var returns interfacesawsiam.IRoleRef
	_jsii_.Get(
		j,
		"role",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) DatasetIntegrationRef() *interfacesawsobservabilityadmin.DatasetIntegrationReference {
	var returns *interfacesawsobservabilityadmin.DatasetIntegrationReference
	_jsii_.Get(
		j,
		"datasetIntegrationRef",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) Env() *interfaces.ResourceEnvironment {
	var returns *interfaces.ResourceEnvironment
	_jsii_.Get(
		j,
		"env",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) GrantPrincipal() awsiam.IPrincipal {
	var returns awsiam.IPrincipal
	_jsii_.Get(
		j,
		"grantPrincipal",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) Node() constructs.Node {
	var returns constructs.Node
	_jsii_.Get(
		j,
		"node",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_IDatasetIntegration) Stack() awscdk.Stack {
	var returns awscdk.Stack
	_jsii_.Get(
		j,
		"stack",
		&returns,
	)
	return returns
}

