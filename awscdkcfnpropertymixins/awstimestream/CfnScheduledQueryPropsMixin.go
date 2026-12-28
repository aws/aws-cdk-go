package awstimestream

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awstimestream/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Create a scheduled query that will be run on your behalf at the configured schedule.
//
// Timestream assumes the execution role provided as part of the `ScheduledQueryExecutionRoleArn` parameter to run the query. You can use the `NotificationConfiguration` parameter to configure notification for your scheduled query operations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_timestream as timestream } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnScheduledQueryPropsMixin = new timestream.CfnScheduledQueryPropsMixin({
//     clientToken: 'clientToken',
//     errorReportConfiguration: {
//       s3Configuration: {
//         bucketName: 'bucketName',
//         encryptionOption: 'encryptionOption',
//         objectKeyPrefix: 'objectKeyPrefix',
//       },
//     },
//     kmsKeyId: 'kmsKeyId',
//     notificationConfiguration: {
//       snsConfiguration: {
//         topicArn: 'topicArn',
//       },
//     },
//     queryString: 'queryString',
//     scheduleConfiguration: {
//       scheduleExpression: 'scheduleExpression',
//     },
//     scheduledQueryExecutionRoleArn: 'scheduledQueryExecutionRoleArn',
//     scheduledQueryName: 'scheduledQueryName',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     targetConfiguration: {
//       timestreamConfiguration: {
//         databaseName: 'databaseName',
//         dimensionMappings: [{
//           dimensionValueType: 'dimensionValueType',
//           name: 'name',
//         }],
//         measureNameColumn: 'measureNameColumn',
//         mixedMeasureMappings: [{
//           measureName: 'measureName',
//           measureValueType: 'measureValueType',
//           multiMeasureAttributeMappings: [{
//             measureValueType: 'measureValueType',
//             sourceColumn: 'sourceColumn',
//             targetMultiMeasureAttributeName: 'targetMultiMeasureAttributeName',
//           }],
//           sourceColumn: 'sourceColumn',
//           targetMeasureName: 'targetMeasureName',
//         }],
//         multiMeasureMappings: {
//           multiMeasureAttributeMappings: [{
//             measureValueType: 'measureValueType',
//             sourceColumn: 'sourceColumn',
//             targetMultiMeasureAttributeName: 'targetMultiMeasureAttributeName',
//           }],
//           targetMultiMeasureName: 'targetMultiMeasureName',
//         },
//         tableName: 'tableName',
//         timeColumn: 'timeColumn',
//       },
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-timestream-scheduledquery.html
//
type CfnScheduledQueryPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnScheduledQueryMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnScheduledQueryPropsMixin
type jsiiProxy_CfnScheduledQueryPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnScheduledQueryPropsMixin) Props() *CfnScheduledQueryMixinProps {
	var returns *CfnScheduledQueryMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnScheduledQueryPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::Timestream::ScheduledQuery`.
func NewCfnScheduledQueryPropsMixin(props *CfnScheduledQueryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnScheduledQueryPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnScheduledQueryPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnScheduledQueryPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnScheduledQueryPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::Timestream::ScheduledQuery`.
func NewCfnScheduledQueryPropsMixin_Override(c CfnScheduledQueryPropsMixin, props *CfnScheduledQueryMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnScheduledQueryPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnScheduledQueryPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnScheduledQueryPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnScheduledQueryPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnScheduledQueryPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_timestream.CfnScheduledQueryPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnScheduledQueryPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnScheduledQueryPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

