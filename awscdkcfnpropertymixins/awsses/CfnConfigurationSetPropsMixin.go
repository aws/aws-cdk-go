package awsses

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsses/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Configuration sets let you create groups of rules that you can apply to the emails you send using Amazon SES.
//
// For more information about using configuration sets, see [Using Amazon SES Configuration Sets](https://docs.aws.amazon.com/ses/latest/dg/using-configuration-sets.html) in the [Amazon SES Developer Guide](https://docs.aws.amazon.com/ses/latest/dg/) .
//
// > *Required permissions:*
// >
// > To apply any of the resource options, you will need to have the corresponding AWS Identity and Access Management (IAM) SES API v2 permissions:
// >
// > - `ses:GetConfigurationSet`
// >
// > - (This permission is replacing the v1 *ses:DescribeConfigurationSet* permission which will not work with these v2 resource options.)
// > - `ses:PutConfigurationSetDeliveryOptions`
// > - `ses:PutConfigurationSetReputationOptions`
// > - `ses:PutConfigurationSetSendingOptions`
// > - `ses:PutConfigurationSetSuppressionOptions`
// > - `ses:PutConfigurationSetTrackingOptions`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ses as ses } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnConfigurationSetPropsMixin = new ses.CfnConfigurationSetPropsMixin({
//     archivingOptions: {
//       archiveArn: 'archiveArn',
//     },
//     deliveryOptions: {
//       maxDeliverySeconds: 123,
//       sendingPoolName: 'sendingPoolName',
//       tlsPolicy: 'tlsPolicy',
//     },
//     name: 'name',
//     reputationOptions: {
//       reputationMetricsEnabled: false,
//     },
//     sendingOptions: {
//       sendingEnabled: false,
//     },
//     suppressionOptions: {
//       suppressedReasons: ['suppressedReasons'],
//       validationOptions: {
//         conditionThreshold: {
//           conditionThresholdEnabled: 'conditionThresholdEnabled',
//           overallConfidenceThreshold: {
//             confidenceVerdictThreshold: 'confidenceVerdictThreshold',
//           },
//         },
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trackingOptions: {
//       customRedirectDomain: 'customRedirectDomain',
//       httpsPolicy: 'httpsPolicy',
//     },
//     vdmOptions: {
//       dashboardOptions: {
//         engagementMetrics: 'engagementMetrics',
//       },
//       guardianOptions: {
//         optimizedSharedDelivery: 'optimizedSharedDelivery',
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ses-configurationset.html
//
type CfnConfigurationSetPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnConfigurationSetMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnConfigurationSetPropsMixin
type jsiiProxy_CfnConfigurationSetPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnConfigurationSetPropsMixin) Props() *CfnConfigurationSetMixinProps {
	var returns *CfnConfigurationSetMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnConfigurationSetPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SES::ConfigurationSet`.
func NewCfnConfigurationSetPropsMixin(props *CfnConfigurationSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnConfigurationSetPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnConfigurationSetPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnConfigurationSetPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SES::ConfigurationSet`.
func NewCfnConfigurationSetPropsMixin_Override(c CfnConfigurationSetPropsMixin, props *CfnConfigurationSetMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnConfigurationSetPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnConfigurationSetPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnConfigurationSetPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_ses.CfnConfigurationSetPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnConfigurationSetPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnConfigurationSetPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

