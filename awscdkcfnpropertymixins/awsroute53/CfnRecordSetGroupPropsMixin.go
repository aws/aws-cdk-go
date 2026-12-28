package awsroute53

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsroute53/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A complex type that contains an optional comment, the name and ID of the hosted zone that you want to make changes in, and values for the records that you want to create.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_route53 as route53 } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnRecordSetGroupPropsMixin = new route53.CfnRecordSetGroupPropsMixin({
//     comment: 'comment',
//     hostedZoneId: 'hostedZoneId',
//     hostedZoneName: 'hostedZoneName',
//     recordSets: [{
//       aliasTarget: {
//         dnsName: 'dnsName',
//         evaluateTargetHealth: false,
//         hostedZoneId: 'hostedZoneId',
//       },
//       cidrRoutingConfig: {
//         collectionId: 'collectionId',
//         locationName: 'locationName',
//       },
//       failover: 'failover',
//       geoLocation: {
//         continentCode: 'continentCode',
//         countryCode: 'countryCode',
//         subdivisionCode: 'subdivisionCode',
//       },
//       geoProximityLocation: {
//         awsRegion: 'awsRegion',
//         bias: 123,
//         coordinates: {
//           latitude: 'latitude',
//           longitude: 'longitude',
//         },
//         localZoneGroup: 'localZoneGroup',
//       },
//       healthCheckId: 'healthCheckId',
//       hostedZoneId: 'hostedZoneId',
//       hostedZoneName: 'hostedZoneName',
//       multiValueAnswer: false,
//       name: 'name',
//       region: 'region',
//       resourceRecords: ['resourceRecords'],
//       setIdentifier: 'setIdentifier',
//       ttl: 'ttl',
//       type: 'type',
//       weight: 123,
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-route53-recordsetgroup.html
//
type CfnRecordSetGroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnRecordSetGroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnRecordSetGroupPropsMixin
type jsiiProxy_CfnRecordSetGroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnRecordSetGroupPropsMixin) Props() *CfnRecordSetGroupMixinProps {
	var returns *CfnRecordSetGroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnRecordSetGroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Route53::RecordSetGroup`.
func NewCfnRecordSetGroupPropsMixin(props *CfnRecordSetGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnRecordSetGroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnRecordSetGroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnRecordSetGroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnRecordSetGroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Route53::RecordSetGroup`.
func NewCfnRecordSetGroupPropsMixin_Override(c CfnRecordSetGroupPropsMixin, props *CfnRecordSetGroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnRecordSetGroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnRecordSetGroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnRecordSetGroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnRecordSetGroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnRecordSetGroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_route53.CfnRecordSetGroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnRecordSetGroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnRecordSetGroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

