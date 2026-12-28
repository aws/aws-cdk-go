package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnMonitoringSchedulePropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnMonitoringScheduleMixinProps: sagemaker.CfnMonitoringScheduleMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html
//
type CfnMonitoringScheduleMixinProps struct {
	// The name of the endpoint using the monitoring schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-endpointname
	//
	EndpointName *string `field:"optional" json:"endpointName" yaml:"endpointName"`
	// Contains the reason a monitoring job failed, if it failed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-failurereason
	//
	FailureReason *string `field:"optional" json:"failureReason" yaml:"failureReason"`
	// Describes metadata on the last execution to run, if there was one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-lastmonitoringexecutionsummary
	//
	LastMonitoringExecutionSummary interface{} `field:"optional" json:"lastMonitoringExecutionSummary" yaml:"lastMonitoringExecutionSummary"`
	// The configuration object that specifies the monitoring schedule and defines the monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-monitoringscheduleconfig
	//
	MonitoringScheduleConfig interface{} `field:"optional" json:"monitoringScheduleConfig" yaml:"monitoringScheduleConfig"`
	// The name of the monitoring schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-monitoringschedulename
	//
	MonitoringScheduleName *string `field:"optional" json:"monitoringScheduleName" yaml:"monitoringScheduleName"`
	// The status of the monitoring schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-monitoringschedulestatus
	//
	MonitoringScheduleStatus *string `field:"optional" json:"monitoringScheduleStatus" yaml:"monitoringScheduleStatus"`
	// An array of key-value pairs to apply to this resource.
	//
	// For more information, see [Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-monitoringschedule.html#cfn-sagemaker-monitoringschedule-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

