package awsses

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsses/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Specifies a configuration set event destination.
//
// *Events* include message sends, deliveries, opens, clicks, bounces, and complaints. *Event destinations* are places that you can send information about these events to. For example, you can send event data to Amazon SNS to receive notifications when you receive bounces or complaints, or you can use Amazon Kinesis Data Firehose to stream data to Amazon S3 for long-term storage.
//
// A single configuration set can include more than one event destination.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnConfigurationSetEventDestinationPropsMixin = new ses.CfnConfigurationSetEventDestinationPropsMixin({
//     configurationSetName: 'configurationSetName',
//     eventDestination: {
//       cloudWatchDestination: {
//         dimensionConfigurations: [{
//           defaultDimensionValue: 'defaultDimensionValue',
//           dimensionName: 'dimensionName',
//           dimensionValueSource: 'dimensionValueSource',
//         }],
//       },
//       enabled: false,
//       eventBridgeDestination: {
//         eventBusArn: 'eventBusArn',
//       },
//       kinesisFirehoseDestination: {
//         deliveryStreamArn: 'deliveryStreamArn',
//         iamRoleArn: 'iamRoleArn',
//       },
//       matchingEventTypes: ['matchingEventTypes'],
//       name: 'name',
//       snsDestination: {
//         topicArn: 'topicArn',
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationseteventdestination.html
//
type CfnConfigurationSetEventDestinationPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnConfigurationSetEventDestinationMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnConfigurationSetEventDestinationPropsMixin
type jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin) Props() *CfnConfigurationSetEventDestinationMixinProps {
	var returns *CfnConfigurationSetEventDestinationMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SES::ConfigurationSetEventDestination`.
func NewCfnConfigurationSetEventDestinationPropsMixin(props *CfnConfigurationSetEventDestinationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnConfigurationSetEventDestinationPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnConfigurationSetEventDestinationPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetEventDestinationPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SES::ConfigurationSetEventDestination`.
func NewCfnConfigurationSetEventDestinationPropsMixin_Override(c CfnConfigurationSetEventDestinationPropsMixin, props *CfnConfigurationSetEventDestinationMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetEventDestinationPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnConfigurationSetEventDestinationPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnConfigurationSetEventDestinationPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetEventDestinationPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnConfigurationSetEventDestinationPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetEventDestinationPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnConfigurationSetEventDestinationPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

