package awsredshiftserverless

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsredshiftserverless/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Resource Type definition for AWS::RedshiftServerless::ExpressConfiguration, the configuration of Amazon Redshift Serverless with express configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnExpressConfigurationPropsMixin = new redshiftserverless.CfnExpressConfigurationPropsMixin({
//     configParameters: [{
//       parameterKey: 'parameterKey',
//       parameterValue: 'parameterValue',
//     }],
//     loggingConfiguration: {
//       logDestinationType: 'logDestinationType',
//       logExports: ['logExports'],
//       s3TableAction: 's3TableAction',
//       s3TableGranularity: 's3TableGranularity',
//       s3TableKmsKeyId: 's3TableKmsKeyId',
//       s3TableNames: ['s3TableNames'],
//       s3TablePublishStatus: {
//         enabledAll: false,
//         lastIngestionTimes: {
//           lastIngestionTimesKey: 'lastIngestionTimes',
//         },
//         s3TableNamespace: 's3TableNamespace',
//         s3Tables: ['s3Tables'],
//       },
//     },
//     maxCapacity: 123,
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-expressconfiguration.html
//
type CfnExpressConfigurationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnExpressConfigurationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnExpressConfigurationPropsMixin
type jsiiProxy_CfnExpressConfigurationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnExpressConfigurationPropsMixin) Props() *CfnExpressConfigurationMixinProps {
	var returns *CfnExpressConfigurationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnExpressConfigurationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RedshiftServerless::ExpressConfiguration`.
func NewCfnExpressConfigurationPropsMixin(props *CfnExpressConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnExpressConfigurationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnExpressConfigurationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnExpressConfigurationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnExpressConfigurationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RedshiftServerless::ExpressConfiguration`.
func NewCfnExpressConfigurationPropsMixin_Override(c CfnExpressConfigurationPropsMixin, props *CfnExpressConfigurationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnExpressConfigurationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnExpressConfigurationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnExpressConfigurationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnExpressConfigurationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnExpressConfigurationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnExpressConfigurationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnExpressConfigurationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnExpressConfigurationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

