package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SageMaker::MonitoringSchedule` resource is an Amazon SageMaker resource type that regularly starts SageMaker processing Jobs to monitor the data captured for a SageMaker endpoint.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnMonitoringSchedulePropsMixin = new sagemaker.CfnMonitoringSchedulePropsMixin({
//     endpointName: 'endpointName',
//     failureReason: 'failureReason',
//     lastMonitoringExecutionSummary: {
//       creationTime: 'creationTime',
//       endpointName: 'endpointName',
//       failureReason: 'failureReason',
//       lastModifiedTime: 'lastModifiedTime',
//       monitoringExecutionStatus: 'monitoringExecutionStatus',
//       monitoringScheduleName: 'monitoringScheduleName',
//       processingJobArn: 'processingJobArn',
//       scheduledTime: 'scheduledTime',
//     },
//     monitoringScheduleConfig: {
//       monitoringJobDefinition: {
//         baselineConfig: {
//           constraintsResource: {
//             s3Uri: 's3Uri',
//           },
//           statisticsResource: {
//             s3Uri: 's3Uri',
//           },
//         },
//         environment: {
//           environmentKey: 'environment',
//         },
//         monitoringAppSpecification: {
//           containerArguments: ['containerArguments'],
//           containerEntrypoint: ['containerEntrypoint'],
//           imageUri: 'imageUri',
//           postAnalyticsProcessorSourceUri: 'postAnalyticsProcessorSourceUri',
//           recordPreprocessorSourceUri: 'recordPreprocessorSourceUri',
//         },
//         monitoringInputs: [{
//           batchTransformInput: {
//             dataCapturedDestinationS3Uri: 'dataCapturedDestinationS3Uri',
//             datasetFormat: {
//               csv: {
//                 header: false,
//               },
//               json: {
//                 line: false,
//               },
//               parquet: false,
//             },
//             excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//             localPath: 'localPath',
//             s3DataDistributionType: 's3DataDistributionType',
//             s3InputMode: 's3InputMode',
//           },
//           endpointInput: {
//             endpointName: 'endpointName',
//             excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//             localPath: 'localPath',
//             s3DataDistributionType: 's3DataDistributionType',
//             s3InputMode: 's3InputMode',
//           },
//         }],
//         monitoringOutputConfig: {
//           kmsKeyId: 'kmsKeyId',
//           monitoringOutputs: [{
//             s3Output: {
//               localPath: 'localPath',
//               s3UploadMode: 's3UploadMode',
//               s3Uri: 's3Uri',
//             },
//           }],
//         },
//         monitoringResources: {
//           clusterConfig: {
//             instanceCount: 123,
//             instanceType: 'instanceType',
//             volumeKmsKeyId: 'volumeKmsKeyId',
//             volumeSizeInGb: 123,
//           },
//         },
//         networkConfig: {
//           enableInterContainerTrafficEncryption: false,
//           enableNetworkIsolation: false,
//           vpcConfig: {
//             securityGroupIds: ['securityGroupIds'],
//             subnets: ['subnets'],
//           },
//         },
//         roleArn: 'roleArn',
//         stoppingCondition: {
//           maxRuntimeInSeconds: 123,
//         },
//       },
//       monitoringJobDefinitionName: 'monitoringJobDefinitionName',
//       monitoringType: 'monitoringType',
//       scheduleConfig: {
//         dataAnalysisEndTime: 'dataAnalysisEndTime',
//         dataAnalysisStartTime: 'dataAnalysisStartTime',
//         scheduleExpression: 'scheduleExpression',
//       },
//     },
//     monitoringScheduleName: 'monitoringScheduleName',
//     monitoringScheduleStatus: 'monitoringScheduleStatus',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html
//
type CfnMonitoringSchedulePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnMonitoringScheduleMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnMonitoringSchedulePropsMixin
type jsiiProxy_CfnMonitoringSchedulePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnMonitoringSchedulePropsMixin) Props() *CfnMonitoringScheduleMixinProps {
	var returns *CfnMonitoringScheduleMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnMonitoringSchedulePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::MonitoringSchedule`.
func NewCfnMonitoringSchedulePropsMixin(props *CfnMonitoringScheduleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnMonitoringSchedulePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnMonitoringSchedulePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnMonitoringSchedulePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnMonitoringSchedulePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::MonitoringSchedule`.
func NewCfnMonitoringSchedulePropsMixin_Override(c CfnMonitoringSchedulePropsMixin, props *CfnMonitoringScheduleMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnMonitoringSchedulePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnMonitoringSchedulePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnMonitoringSchedulePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnMonitoringSchedulePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnMonitoringSchedulePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnMonitoringSchedulePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnMonitoringSchedulePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnMonitoringSchedulePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

