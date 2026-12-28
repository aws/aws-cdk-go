package awssam

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssam/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// https://github.com/aws/serverless-application-model/blob/master/versions/2016-10-31.md#awsserverlesshttpapi.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const authorizers: any;
//   declare const definitionBody: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnHttpApiPropsMixin = new sam.CfnHttpApiPropsMixin({
//     accessLogSetting: {
//       destinationArn: 'destinationArn',
//       format: 'format',
//     },
//     auth: {
//       authorizers: authorizers,
//       defaultAuthorizer: 'defaultAuthorizer',
//     },
//     corsConfiguration: false,
//     defaultRouteSettings: {
//       dataTraceEnabled: false,
//       detailedMetricsEnabled: false,
//       loggingLevel: 'loggingLevel',
//       throttlingBurstLimit: 123,
//       throttlingRateLimit: 123,
//     },
//     definitionBody: definitionBody,
//     definitionUri: 'definitionUri',
//     description: 'description',
//     disableExecuteApiEndpoint: false,
//     domain: {
//       basePath: 'basePath',
//       certificateArn: 'certificateArn',
//       domainName: 'domainName',
//       endpointConfiguration: 'endpointConfiguration',
//       mutualTlsAuthentication: {
//         truststoreUri: 'truststoreUri',
//         truststoreVersion: false,
//       },
//       route53: {
//         distributedDomainName: 'distributedDomainName',
//         evaluateTargetHealth: false,
//         hostedZoneId: 'hostedZoneId',
//         hostedZoneName: 'hostedZoneName',
//         ipV6: false,
//       },
//       securityPolicy: 'securityPolicy',
//     },
//     failOnWarnings: false,
//     routeSettings: {
//       dataTraceEnabled: false,
//       detailedMetricsEnabled: false,
//       loggingLevel: 'loggingLevel',
//       throttlingBurstLimit: 123,
//       throttlingRateLimit: 123,
//     },
//     stageName: 'stageName',
//     stageVariables: {
//       stageVariablesKey: 'stageVariables',
//     },
//     tags: {
//       tagsKey: 'tags',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-httpapi.html
//
type CfnHttpApiPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnHttpApiMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnHttpApiPropsMixin
type jsiiProxy_CfnHttpApiPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnHttpApiPropsMixin) Props() *CfnHttpApiMixinProps {
	var returns *CfnHttpApiMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnHttpApiPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Serverless::HttpApi`.
func NewCfnHttpApiPropsMixin(props *CfnHttpApiMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnHttpApiPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnHttpApiPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnHttpApiPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnHttpApiPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Serverless::HttpApi`.
func NewCfnHttpApiPropsMixin_Override(c CfnHttpApiPropsMixin, props *CfnHttpApiMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnHttpApiPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnHttpApiPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnHttpApiPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnHttpApiPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnHttpApiPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnHttpApiPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnHttpApiPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnHttpApiPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

