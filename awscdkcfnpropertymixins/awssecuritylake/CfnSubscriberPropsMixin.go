package awssecuritylake

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssecuritylake/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a subscriber for accounts that are already enabled in Amazon Security Lake.
//
// You can create a subscriber with access to data in the current AWS Region.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_securitylake as securitylake } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnSubscriberPropsMixin = new securitylake.CfnSubscriberPropsMixin({
//     accessTypes: ['accessTypes'],
//     dataLakeArn: 'dataLakeArn',
//     sources: [{
//       awsLogSource: {
//         sourceName: 'sourceName',
//         sourceVersion: 'sourceVersion',
//       },
//       customLogSource: {
//         sourceName: 'sourceName',
//         sourceVersion: 'sourceVersion',
//       },
//     }],
//     subscriberDescription: 'subscriberDescription',
//     subscriberIdentity: {
//       externalId: 'externalId',
//       principal: 'principal',
//     },
//     subscriberName: 'subscriberName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-securitylake-subscriber.html
//
type CfnSubscriberPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnSubscriberMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnSubscriberPropsMixin
type jsiiProxy_CfnSubscriberPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnSubscriberPropsMixin) Props() *CfnSubscriberMixinProps {
	var returns *CfnSubscriberMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnSubscriberPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SecurityLake::Subscriber`.
func NewCfnSubscriberPropsMixin(props *CfnSubscriberMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnSubscriberPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnSubscriberPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnSubscriberPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securitylake.CfnSubscriberPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SecurityLake::Subscriber`.
func NewCfnSubscriberPropsMixin_Override(c CfnSubscriberPropsMixin, props *CfnSubscriberMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_securitylake.CfnSubscriberPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnSubscriberPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnSubscriberPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_securitylake.CfnSubscriberPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnSubscriberPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_securitylake.CfnSubscriberPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnSubscriberPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnSubscriberPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

