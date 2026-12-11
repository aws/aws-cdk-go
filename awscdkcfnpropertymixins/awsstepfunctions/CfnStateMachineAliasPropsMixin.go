package awsstepfunctions

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsstepfunctions/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Represents a state machine [alias](https://docs.aws.amazon.com/step-functions/latest/dg/concepts-state-machine-alias.html) . An alias routes traffic to one or two versions of the same state machine.
//
// You can create up to 100 aliases for each state machine.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//   import cdk "github.com/aws/aws-cdk-go/awscdk"
//
//   var mergeStrategy IMergeStrategy
//
//   cfnStateMachineAliasPropsMixin := awscdkcfnpropertymixins.Aws_stepfunctions.NewCfnStateMachineAliasPropsMixin(&CfnStateMachineAliasMixinProps{
//   	DeploymentPreference: &DeploymentPreferenceProperty{
//   		Alarms: &[]*string{
//   			jsii.String("alarms"),
//   		},
//   		Interval: jsii.Number(123),
//   		Percentage: jsii.Number(123),
//   		StateMachineVersionArn: jsii.String("stateMachineVersionArn"),
//   		Type: jsii.String("type"),
//   	},
//   	Description: jsii.String("description"),
//   	Name: jsii.String("name"),
//   	RoutingConfiguration: &[]interface{}{
//   		&RoutingConfigurationVersionProperty{
//   			StateMachineVersionArn: jsii.String("stateMachineVersionArn"),
//   			Weight: jsii.Number(123),
//   		},
//   	},
//   	StateMachineArn: jsii.String("stateMachineArn"),
//   }, &CfnPropertyMixinOptions{
//   	Strategy: mergeStrategy,
//   })
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-stepfunctions-statemachinealias.html
//
type CfnStateMachineAliasPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnStateMachineAliasMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnStateMachineAliasPropsMixin
type jsiiProxy_CfnStateMachineAliasPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnStateMachineAliasPropsMixin) Props() *CfnStateMachineAliasMixinProps {
	var returns *CfnStateMachineAliasMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnStateMachineAliasPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::StepFunctions::StateMachineAlias`.
func NewCfnStateMachineAliasPropsMixin(props *CfnStateMachineAliasMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnStateMachineAliasPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnStateMachineAliasPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnStateMachineAliasPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachineAliasPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::StepFunctions::StateMachineAlias`.
func NewCfnStateMachineAliasPropsMixin_Override(c CfnStateMachineAliasPropsMixin, props *CfnStateMachineAliasMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachineAliasPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnStateMachineAliasPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnStateMachineAliasPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachineAliasPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnStateMachineAliasPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_stepfunctions.CfnStateMachineAliasPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnStateMachineAliasPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnStateMachineAliasPropsMixin) Supports(construct constructs.IConstruct) *bool {
	if err := c.validateSupportsParameters(construct); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.Invoke(
		c,
		"supports",
		[]interface{}{construct},
		&returns,
	)

	return returns
}

