package awssam

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssam/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// https://github.com/awslabs/serverless-application-model/blob/master/versions/2016-10-31.md#awsserverlessfunction.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sam as sam } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const assumeRolePolicyDocument: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnFunctionPropsMixin = new sam.CfnFunctionPropsMixin({
//     architectures: ['architectures'],
//     assumeRolePolicyDocument: assumeRolePolicyDocument,
//     autoPublishAlias: 'autoPublishAlias',
//     autoPublishCodeSha256: 'autoPublishCodeSha256',
//     codeSigningConfigArn: 'codeSigningConfigArn',
//     codeUri: 'codeUri',
//     deadLetterQueue: {
//       targetArn: 'targetArn',
//       type: 'type',
//     },
//     deploymentPreference: {
//       alarms: ['alarms'],
//       enabled: false,
//       hooks: {
//         postTraffic: 'postTraffic',
//         preTraffic: 'preTraffic',
//       },
//       role: 'role',
//       type: 'type',
//     },
//     description: 'description',
//     environment: {
//       variables: {
//         variablesKey: 'variables',
//       },
//     },
//     ephemeralStorage: {
//       size: 123,
//     },
//     eventInvokeConfig: {
//       destinationConfig: {
//         onFailure: {
//           destination: 'destination',
//           type: 'type',
//         },
//         onSuccess: {
//           destination: 'destination',
//           type: 'type',
//         },
//       },
//       maximumEventAgeInSeconds: 123,
//       maximumRetryAttempts: 123,
//     },
//     events: {
//       eventsKey: {
//         properties: {
//           skillId: 'skillId',
//         },
//         type: 'type',
//       },
//     },
//     fileSystemConfigs: [{
//       arn: 'arn',
//       localMountPath: 'localMountPath',
//     }],
//     functionName: 'functionName',
//     functionUrlConfig: {
//       authType: 'authType',
//       cors: 'cors',
//       invokeMode: 'invokeMode',
//     },
//     handler: 'handler',
//     imageConfig: {
//       command: ['command'],
//       entryPoint: ['entryPoint'],
//       workingDirectory: 'workingDirectory',
//     },
//     imageUri: 'imageUri',
//     inlineCode: 'inlineCode',
//     kmsKeyArn: 'kmsKeyArn',
//     layers: ['layers'],
//     memorySize: 123,
//     packageType: 'packageType',
//     permissionsBoundary: 'permissionsBoundary',
//     policies: 'policies',
//     provisionedConcurrencyConfig: {
//       provisionedConcurrentExecutions: 'provisionedConcurrentExecutions',
//     },
//     reservedConcurrentExecutions: 123,
//     role: 'role',
//     runtime: 'runtime',
//     tags: {
//       tagsKey: 'tags',
//     },
//     timeout: 123,
//     tracing: 'tracing',
//     versionDescription: 'versionDescription',
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnetIds: ['subnetIds'],
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-serverless-function.html
//
type CfnFunctionPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnFunctionMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnFunctionPropsMixin
type jsiiProxy_CfnFunctionPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnFunctionPropsMixin) Props() *CfnFunctionMixinProps {
	var returns *CfnFunctionMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnFunctionPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Serverless::Function`.
func NewCfnFunctionPropsMixin(props *CfnFunctionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnFunctionPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnFunctionPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnFunctionPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnFunctionPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Serverless::Function`.
func NewCfnFunctionPropsMixin_Override(c CfnFunctionPropsMixin, props *CfnFunctionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnFunctionPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnFunctionPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnFunctionPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnFunctionPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnFunctionPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sam.CfnFunctionPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnFunctionPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnFunctionPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

