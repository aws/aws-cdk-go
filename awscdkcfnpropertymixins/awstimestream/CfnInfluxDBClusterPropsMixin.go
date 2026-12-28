package awstimestream

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awstimestream/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The AWS::Timestream::InfluxDBCluster resource creates an InfluxDB cluster.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnInfluxDBClusterPropsMixin = new timestream.CfnInfluxDBClusterPropsMixin({
//     allocatedStorage: 123,
//     bucket: 'bucket',
//     dbInstanceType: 'dbInstanceType',
//     dbParameterGroupIdentifier: 'dbParameterGroupIdentifier',
//     dbStorageType: 'dbStorageType',
//     deploymentType: 'deploymentType',
//     failoverMode: 'failoverMode',
//     kmsKeyId: 'kmsKeyId',
//     logDeliveryConfiguration: {
//       s3Configuration: {
//         bucketName: 'bucketName',
//         enabled: false,
//       },
//     },
//     maintenanceSchedule: {
//       preferredMaintenanceWindow: 'preferredMaintenanceWindow',
//       timezone: 'timezone',
//     },
//     name: 'name',
//     networkType: 'networkType',
//     organization: 'organization',
//     password: 'password',
//     port: 123,
//     publiclyAccessible: false,
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     username: 'username',
//     vpcSecurityGroupIds: ['vpcSecurityGroupIds'],
//     vpcSubnetIds: ['vpcSubnetIds'],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-timestream-influxdbcluster.html
//
type CfnInfluxDBClusterPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnInfluxDBClusterMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnInfluxDBClusterPropsMixin
type jsiiProxy_CfnInfluxDBClusterPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnInfluxDBClusterPropsMixin) Props() *CfnInfluxDBClusterMixinProps {
	var returns *CfnInfluxDBClusterMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnInfluxDBClusterPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Timestream::InfluxDBCluster`.
func NewCfnInfluxDBClusterPropsMixin(props *CfnInfluxDBClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnInfluxDBClusterPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnInfluxDBClusterPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnInfluxDBClusterPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnInfluxDBClusterPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Timestream::InfluxDBCluster`.
func NewCfnInfluxDBClusterPropsMixin_Override(c CfnInfluxDBClusterPropsMixin, props *CfnInfluxDBClusterMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnInfluxDBClusterPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnInfluxDBClusterPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnInfluxDBClusterPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnInfluxDBClusterPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnInfluxDBClusterPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnInfluxDBClusterPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnInfluxDBClusterPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnInfluxDBClusterPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

