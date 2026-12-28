package awsssmquicksetup

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsssmquicksetup/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a Quick Setup configuration manager resource.
//
// This object is a collection of desired state configurations for multiple configuration definitions and summaries describing the deployments of those definitions.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmquicksetup as ssmquicksetup } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnConfigurationManagerPropsMixin = new ssmquicksetup.CfnConfigurationManagerPropsMixin({
//     configurationDefinitions: [{
//       id: 'id',
//       localDeploymentAdministrationRoleArn: 'localDeploymentAdministrationRoleArn',
//       localDeploymentExecutionRoleName: 'localDeploymentExecutionRoleName',
//       parameters: {
//         parametersKey: 'parameters',
//       },
//       type: 'type',
//       typeVersion: 'typeVersion',
//     }],
//     description: 'description',
//     name: 'name',
//     tags: {
//       tagsKey: 'tags',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmquicksetup-configurationmanager.html
//
type CfnConfigurationManagerPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnConfigurationManagerMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnConfigurationManagerPropsMixin
type jsiiProxy_CfnConfigurationManagerPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnConfigurationManagerPropsMixin) Props() *CfnConfigurationManagerMixinProps {
	var returns *CfnConfigurationManagerMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnConfigurationManagerPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SSMQuickSetup::ConfigurationManager`.
func NewCfnConfigurationManagerPropsMixin(props *CfnConfigurationManagerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnConfigurationManagerPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnConfigurationManagerPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnConfigurationManagerPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssmquicksetup.CfnConfigurationManagerPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SSMQuickSetup::ConfigurationManager`.
func NewCfnConfigurationManagerPropsMixin_Override(c CfnConfigurationManagerPropsMixin, props *CfnConfigurationManagerMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ssmquicksetup.CfnConfigurationManagerPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnConfigurationManagerPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnConfigurationManagerPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ssmquicksetup.CfnConfigurationManagerPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnConfigurationManagerPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ssmquicksetup.CfnConfigurationManagerPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnConfigurationManagerPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnConfigurationManagerPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

