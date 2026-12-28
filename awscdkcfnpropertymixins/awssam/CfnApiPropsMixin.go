package awssam

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssam/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// https://github.com/awslabs/serverless-application-model/blob/master/versions/2016-10-31.md#awsserverlessapi.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const authorizers: any;
//   declare const definitionBody: any;
//   declare const gatewayResponses: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const methodSettings: any;
//   declare const models: any;
//   const cfnApiPropsMixin = new sam.CfnApiPropsMixin({
//     accessLogSetting: {
//       destinationArn: 'destinationArn',
//       format: 'format',
//     },
//     alwaysDeploy: false,
//     auth: {
//       addDefaultAuthorizerToCorsPreflight: false,
//       authorizers: authorizers,
//       defaultAuthorizer: 'defaultAuthorizer',
//     },
//     binaryMediaTypes: ['binaryMediaTypes'],
//     cacheClusterEnabled: false,
//     cacheClusterSize: 'cacheClusterSize',
//     canarySetting: {
//       deploymentId: 'deploymentId',
//       percentTraffic: 123,
//       stageVariableOverrides: {
//         stageVariableOverridesKey: 'stageVariableOverrides',
//       },
//       useStageCache: false,
//     },
//     cors: 'cors',
//     definitionBody: definitionBody,
//     definitionUri: 'definitionUri',
//     description: 'description',
//     disableExecuteApiEndpoint: false,
//     domain: {
//       basePath: ['basePath'],
//       certificateArn: 'certificateArn',
//       domainName: 'domainName',
//       endpointConfiguration: 'endpointConfiguration',
//       mutualTlsAuthentication: {
//         truststoreUri: 'truststoreUri',
//         truststoreVersion: 'truststoreVersion',
//       },
//       ownershipVerificationCertificateArn: 'ownershipVerificationCertificateArn',
//       route53: {
//         distributedDomainName: 'distributedDomainName',
//         evaluateTargetHealth: false,
//         hostedZoneId: 'hostedZoneId',
//         hostedZoneName: 'hostedZoneName',
//         ipV6: false,
//       },
//       securityPolicy: 'securityPolicy',
//     },
//     endpointConfiguration: 'endpointConfiguration',
//     gatewayResponses: gatewayResponses,
//     methodSettings: [methodSettings],
//     minimumCompressionSize: 123,
//     models: models,
//     name: 'name',
//     openApiVersion: 'openApiVersion',
//     stageName: 'stageName',
//     tags: {
//       tagsKey: 'tags',
//     },
//     tracingEnabled: false,
//     variables: {
//       variablesKey: 'variables',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-api.html
//
type CfnApiPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnApiMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnApiPropsMixin
type jsiiProxy_CfnApiPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnApiPropsMixin) Props() *CfnApiMixinProps {
	var returns *CfnApiMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnApiPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Serverless::Api`.
func NewCfnApiPropsMixin(props *CfnApiMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnApiPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnApiPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnApiPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnApiPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Serverless::Api`.
func NewCfnApiPropsMixin_Override(c CfnApiPropsMixin, props *CfnApiMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnApiPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnApiPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnApiPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnApiPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnApiPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnApiPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnApiPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnApiPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

