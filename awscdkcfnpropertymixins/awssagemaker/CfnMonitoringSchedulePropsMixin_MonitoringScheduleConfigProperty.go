package awssagemaker


// Configures the monitoring schedule and defines the monitoring job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const monitoringScheduleConfigProperty: sagemaker.CfnMonitoringSchedulePropsMixin.MonitoringScheduleConfigProperty = {
//     monitoringJobDefinition: {
//       baselineConfig: {
//         constraintsResource: {
//           s3Uri: 's3Uri',
//         },
//         statisticsResource: {
//           s3Uri: 's3Uri',
//         },
//       },
//       environment: {
//         environmentKey: 'environment',
//       },
//       monitoringAppSpecification: {
//         containerArguments: ['containerArguments'],
//         containerEntrypoint: ['containerEntrypoint'],
//         imageUri: 'imageUri',
//         postAnalyticsProcessorSourceUri: 'postAnalyticsProcessorSourceUri',
//         recordPreprocessorSourceUri: 'recordPreprocessorSourceUri',
//       },
//       monitoringInputs: [{
//         batchTransformInput: {
//           dataCapturedDestinationS3Uri: 'dataCapturedDestinationS3Uri',
//           datasetFormat: {
//             csv: {
//               header: false,
//             },
//             json: {
//               line: false,
//             },
//             parquet: false,
//           },
//           excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//           localPath: 'localPath',
//           s3DataDistributionType: 's3DataDistributionType',
//           s3InputMode: 's3InputMode',
//         },
//         endpointInput: {
//           endpointName: 'endpointName',
//           excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//           localPath: 'localPath',
//           s3DataDistributionType: 's3DataDistributionType',
//           s3InputMode: 's3InputMode',
//         },
//       }],
//       monitoringOutputConfig: {
//         kmsKeyId: 'kmsKeyId',
//         monitoringOutputs: [{
//           s3Output: {
//             localPath: 'localPath',
//             s3UploadMode: 's3UploadMode',
//             s3Uri: 's3Uri',
//           },
//         }],
//       },
//       monitoringResources: {
//         clusterConfig: {
//           instanceCount: 123,
//           instanceType: 'instanceType',
//           volumeKmsKeyId: 'volumeKmsKeyId',
//           volumeSizeInGb: 123,
//         },
//       },
//       networkConfig: {
//         enableInterContainerTrafficEncryption: false,
//         enableNetworkIsolation: false,
//         vpcConfig: {
//           securityGroupIds: ['securityGroupIds'],
//           subnets: ['subnets'],
//         },
//       },
//       roleArn: 'roleArn',
//       stoppingCondition: {
//         maxRuntimeInSeconds: 123,
//       },
//     },
//     monitoringJobDefinitionName: 'monitoringJobDefinitionName',
//     monitoringType: 'monitoringType',
//     scheduleConfig: {
//       dataAnalysisEndTime: 'dataAnalysisEndTime',
//       dataAnalysisStartTime: 'dataAnalysisStartTime',
//       scheduleExpression: 'scheduleExpression',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringscheduleconfig.html
//
type CfnMonitoringSchedulePropsMixin_MonitoringScheduleConfigProperty struct {
	// Defines the monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringscheduleconfig.html#cfn-sagemaker-monitoringschedule-monitoringscheduleconfig-monitoringjobdefinition
	//
	MonitoringJobDefinition interface{} `field:"optional" json:"monitoringJobDefinition" yaml:"monitoringJobDefinition"`
	// The name of the monitoring job definition to schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringscheduleconfig.html#cfn-sagemaker-monitoringschedule-monitoringscheduleconfig-monitoringjobdefinitionname
	//
	MonitoringJobDefinitionName *string `field:"optional" json:"monitoringJobDefinitionName" yaml:"monitoringJobDefinitionName"`
	// The type of the monitoring job definition to schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringscheduleconfig.html#cfn-sagemaker-monitoringschedule-monitoringscheduleconfig-monitoringtype
	//
	MonitoringType *string `field:"optional" json:"monitoringType" yaml:"monitoringType"`
	// Configures the monitoring schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringscheduleconfig.html#cfn-sagemaker-monitoringschedule-monitoringscheduleconfig-scheduleconfig
	//
	ScheduleConfig interface{} `field:"optional" json:"scheduleConfig" yaml:"scheduleConfig"`
}

