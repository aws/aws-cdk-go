package awssns

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssns/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SNS::Topic` resource creates a topic to which notifications can be published.
//
// > One account can create a maximum of 100,000 standard topics and 1,000 FIFO topics. For more information, see [Amazon  endpoints and quotas](https://docs.aws.amazon.com/general/latest/gr/sns.html) in the *AWS General Reference* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sns as sns } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const archivePolicy: any;
//   declare const dataProtectionPolicy: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnTopicPropsMixin = new sns.CfnTopicPropsMixin({
//     archivePolicy: archivePolicy,
//     contentBasedDeduplication: false,
//     dataProtectionPolicy: dataProtectionPolicy,
//     deliveryStatusLogging: [{
//       failureFeedbackRoleArn: 'failureFeedbackRoleArn',
//       protocol: 'protocol',
//       successFeedbackRoleArn: 'successFeedbackRoleArn',
//       successFeedbackSampleRate: 'successFeedbackSampleRate',
//     }],
//     displayName: 'displayName',
//     fifoThroughputScope: 'fifoThroughputScope',
//     fifoTopic: false,
//     kmsMasterKeyId: 'kmsMasterKeyId',
//     maximumMessageSize: 123,
//     signatureVersion: 'signatureVersion',
//     subscription: [{
//       endpoint: 'endpoint',
//       protocol: 'protocol',
//     }],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     topicName: 'topicName',
//     tracingConfig: 'tracingConfig',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sns-topic.html
//
type CfnTopicPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnTopicMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnTopicPropsMixin
type jsiiProxy_CfnTopicPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnTopicPropsMixin) Props() *CfnTopicMixinProps {
	var returns *CfnTopicMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnTopicPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SNS::Topic`.
func NewCfnTopicPropsMixin(props *CfnTopicMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnTopicPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnTopicPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnTopicPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sns.CfnTopicPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SNS::Topic`.
func NewCfnTopicPropsMixin_Override(c CfnTopicPropsMixin, props *CfnTopicMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sns.CfnTopicPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnTopicPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnTopicPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sns.CfnTopicPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnTopicPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sns.CfnTopicPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnTopicPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnTopicPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

