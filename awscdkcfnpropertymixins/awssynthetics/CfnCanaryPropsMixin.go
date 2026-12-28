package awssynthetics

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssynthetics/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates or updates a canary.
//
// Canaries are scripts that monitor your endpoints and APIs from the outside-in. Canaries help you check the availability and latency of your web services and troubleshoot anomalies by investigating load time data, screenshots of the UI, logs, and metrics. You can set up a canary to run continuously or just once.
//
// Canaries are automated scripts that run at specified intervals against an endpoint. They include Python or Node.js code to create a Lambda function. This code needs to be packaged in a certain way, depending on the language. For more information, see [Writing a canary script](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Synthetics_Canaries_WritingCanary.html) .
//
// To create canaries, you must have the `CloudWatchSyntheticsFullAccess` policy. If you are creating a new IAM role for the canary, you also need the the `iam:CreateRole` , `iam:CreatePolicy` and `iam:AttachRolePolicy` permissions. For more information, see [Necessary Roles and Permissions](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/CloudWatch_Synthetics_Canaries_Roles) .
//
// Do not include secrets or proprietary information in your canary names. The canary name makes up part of the Amazon Resource Name (ARN) for the canary, and the ARN is included in outbound calls over the internet. For more information, see [Security Considerations for Synthetics Canaries](https://docs.aws.amazon.com/AmazonCloudWatch/latest/monitoring/servicelens_canaries_security.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_synthetics as synthetics } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnCanaryPropsMixin = new synthetics.CfnCanaryPropsMixin({
//     artifactConfig: {
//       s3Encryption: {
//         encryptionMode: 'encryptionMode',
//         kmsKeyArn: 'kmsKeyArn',
//       },
//     },
//     artifactS3Location: 'artifactS3Location',
//     browserConfigs: [{
//       browserType: 'browserType',
//     }],
//     code: {
//       blueprintTypes: ['blueprintTypes'],
//       dependencies: [{
//         reference: 'reference',
//         type: 'type',
//       }],
//       handler: 'handler',
//       s3Bucket: 's3Bucket',
//       s3Key: 's3Key',
//       s3ObjectVersion: 's3ObjectVersion',
//       script: 'script',
//       sourceLocationArn: 'sourceLocationArn',
//     },
//     deleteLambdaResourcesOnCanaryDeletion: false,
//     dryRunAndUpdate: false,
//     executionRoleArn: 'executionRoleArn',
//     failureRetentionPeriod: 123,
//     kmsKeyArn: 'kmsKeyArn',
//     name: 'name',
//     provisionedResourceCleanup: 'provisionedResourceCleanup',
//     replicas: [{
//       canaryState: 'canaryState',
//       kmsKeyArn: 'kmsKeyArn',
//       lastModified: 123,
//       location: 'location',
//       replicationStatus: {
//         state: 'state',
//       },
//       resourcesToReplicateTags: ['resourcesToReplicateTags'],
//       tags: [{
//         key: 'key',
//         value: 'value',
//       }],
//       vpcConfig: {
//         ipv6AllowedForDualStack: false,
//         securityGroupIds: ['securityGroupIds'],
//         subnetIds: ['subnetIds'],
//         vpcId: 'vpcId',
//       },
//     }],
//     resourcesToReplicateTags: ['resourcesToReplicateTags'],
//     runConfig: {
//       activeTracing: false,
//       environmentVariables: {
//         environmentVariablesKey: 'environmentVariables',
//       },
//       ephemeralStorage: 123,
//       memoryInMb: 123,
//       timeoutInSeconds: 123,
//     },
//     runtimeVersion: 'runtimeVersion',
//     schedule: {
//       durationInSeconds: 'durationInSeconds',
//       expression: 'expression',
//       retryConfig: {
//         maxRetries: 123,
//       },
//     },
//     startCanaryAfterCreation: false,
//     successRetentionPeriod: 123,
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     visualReference: {
//       baseCanaryRunId: 'baseCanaryRunId',
//       baseScreenshots: [{
//         ignoreCoordinates: ['ignoreCoordinates'],
//         screenshotName: 'screenshotName',
//       }],
//       browserType: 'browserType',
//     },
//     visualReferences: [{
//       baseCanaryRunId: 'baseCanaryRunId',
//       baseScreenshots: [{
//         ignoreCoordinates: ['ignoreCoordinates'],
//         screenshotName: 'screenshotName',
//       }],
//       browserType: 'browserType',
//     }],
//     vpcConfig: {
//       ipv6AllowedForDualStack: false,
//       securityGroupIds: ['securityGroupIds'],
//       subnetIds: ['subnetIds'],
//       vpcId: 'vpcId',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-synthetics-canary.html
//
type CfnCanaryPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnCanaryMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnCanaryPropsMixin
type jsiiProxy_CfnCanaryPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnCanaryPropsMixin) Props() *CfnCanaryMixinProps {
	var returns *CfnCanaryMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnCanaryPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Synthetics::Canary`.
func NewCfnCanaryPropsMixin(props *CfnCanaryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnCanaryPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnCanaryPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnCanaryPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_synthetics.CfnCanaryPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Synthetics::Canary`.
func NewCfnCanaryPropsMixin_Override(c CfnCanaryPropsMixin, props *CfnCanaryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_synthetics.CfnCanaryPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnCanaryPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnCanaryPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_synthetics.CfnCanaryPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnCanaryPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_synthetics.CfnCanaryPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnCanaryPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnCanaryPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

