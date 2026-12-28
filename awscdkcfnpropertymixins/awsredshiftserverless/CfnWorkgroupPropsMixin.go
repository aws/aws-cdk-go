package awsredshiftserverless

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awsredshiftserverless/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The collection of compute resources in Amazon Redshift Serverless.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_redshiftserverless as redshiftserverless } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnWorkgroupPropsMixin = new redshiftserverless.CfnWorkgroupPropsMixin({
//     baseCapacity: 123,
//     configParameters: [{
//       parameterKey: 'parameterKey',
//       parameterValue: 'parameterValue',
//     }],
//     enhancedVpcRouting: false,
//     maxCapacity: 123,
//     namespaceName: 'namespaceName',
//     port: 123,
//     pricePerformanceTarget: {
//       level: 123,
//       status: 'status',
//     },
//     publiclyAccessible: false,
//     recoveryPointId: 'recoveryPointId',
//     securityGroupIds: ['securityGroupIds'],
//     snapshotArn: 'snapshotArn',
//     snapshotName: 'snapshotName',
//     snapshotOwnerAccount: 'snapshotOwnerAccount',
//     subnetIds: ['subnetIds'],
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trackName: 'trackName',
//     workgroup: {
//       baseCapacity: 123,
//       configParameters: [{
//         parameterKey: 'parameterKey',
//         parameterValue: 'parameterValue',
//       }],
//       creationDate: 'creationDate',
//       endpoint: {
//         address: 'address',
//         port: 123,
//         vpcEndpoints: [{
//           networkInterfaces: [{
//             availabilityZone: 'availabilityZone',
//             networkInterfaceId: 'networkInterfaceId',
//             privateIpAddress: 'privateIpAddress',
//             subnetId: 'subnetId',
//           }],
//           vpcEndpointId: 'vpcEndpointId',
//           vpcId: 'vpcId',
//         }],
//       },
//       enhancedVpcRouting: false,
//       maxCapacity: 123,
//       namespaceName: 'namespaceName',
//       pricePerformanceTarget: {
//         level: 123,
//         status: 'status',
//       },
//       publiclyAccessible: false,
//       securityGroupIds: ['securityGroupIds'],
//       status: 'status',
//       subnetIds: ['subnetIds'],
//       trackName: 'trackName',
//       workgroupArn: 'workgroupArn',
//       workgroupId: 'workgroupId',
//       workgroupName: 'workgroupName',
//     },
//     workgroupName: 'workgroupName',
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-redshiftserverless-workgroup.html
//
type CfnWorkgroupPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnWorkgroupMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnWorkgroupPropsMixin
type jsiiProxy_CfnWorkgroupPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnWorkgroupPropsMixin) Props() *CfnWorkgroupMixinProps {
	var returns *CfnWorkgroupMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnWorkgroupPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::RedshiftServerless::Workgroup`.
func NewCfnWorkgroupPropsMixin(props *CfnWorkgroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnWorkgroupPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnWorkgroupPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnWorkgroupPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnWorkgroupPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::RedshiftServerless::Workgroup`.
func NewCfnWorkgroupPropsMixin_Override(c CfnWorkgroupPropsMixin, props *CfnWorkgroupMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnWorkgroupPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnWorkgroupPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnWorkgroupPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnWorkgroupPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnWorkgroupPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_redshiftserverless.CfnWorkgroupPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnWorkgroupPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnWorkgroupPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

