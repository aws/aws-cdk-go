package awssagemaker


// Defines the monitoring job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const monitoringJobDefinitionProperty: sagemaker.CfnMonitoringSchedulePropsMixin.MonitoringJobDefinitionProperty = {
//     baselineConfig: {
//       constraintsResource: {
//         s3Uri: 's3Uri',
//       },
//       statisticsResource: {
//         s3Uri: 's3Uri',
//       },
//     },
//     environment: {
//       environmentKey: 'environment',
//     },
//     monitoringAppSpecification: {
//       containerArguments: ['containerArguments'],
//       containerEntrypoint: ['containerEntrypoint'],
//       imageUri: 'imageUri',
//       postAnalyticsProcessorSourceUri: 'postAnalyticsProcessorSourceUri',
//       recordPreprocessorSourceUri: 'recordPreprocessorSourceUri',
//     },
//     monitoringInputs: [{
//       batchTransformInput: {
//         dataCapturedDestinationS3Uri: 'dataCapturedDestinationS3Uri',
//         datasetFormat: {
//           csv: {
//             header: false,
//           },
//           json: {
//             line: false,
//           },
//           parquet: false,
//         },
//         excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//         localPath: 'localPath',
//         s3DataDistributionType: 's3DataDistributionType',
//         s3InputMode: 's3InputMode',
//       },
//       endpointInput: {
//         endpointName: 'endpointName',
//         excludeFeaturesAttribute: 'excludeFeaturesAttribute',
//         localPath: 'localPath',
//         s3DataDistributionType: 's3DataDistributionType',
//         s3InputMode: 's3InputMode',
//       },
//     }],
//     monitoringOutputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       monitoringOutputs: [{
//         s3Output: {
//           localPath: 'localPath',
//           s3UploadMode: 's3UploadMode',
//           s3Uri: 's3Uri',
//         },
//       }],
//     },
//     monitoringResources: {
//       clusterConfig: {
//         instanceCount: 123,
//         instanceType: 'instanceType',
//         volumeKmsKeyId: 'volumeKmsKeyId',
//         volumeSizeInGb: 123,
//       },
//     },
//     networkConfig: {
//       enableInterContainerTrafficEncryption: false,
//       enableNetworkIsolation: false,
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//     },
//     roleArn: 'roleArn',
//     stoppingCondition: {
//       maxRuntimeInSeconds: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html
//
type CfnMonitoringSchedulePropsMixin_MonitoringJobDefinitionProperty struct {
	// Baseline configuration used to validate that the data conforms to the specified constraints and statistics.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-baselineconfig
	//
	BaselineConfig interface{} `field:"optional" json:"baselineConfig" yaml:"baselineConfig"`
	// Sets the environment variables in the Docker container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-environment
	//
	Environment interface{} `field:"optional" json:"environment" yaml:"environment"`
	// Configures the monitoring job to run a specified Docker container image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-monitoringappspecification
	//
	MonitoringAppSpecification interface{} `field:"optional" json:"monitoringAppSpecification" yaml:"monitoringAppSpecification"`
	// The array of inputs for the monitoring job.
	//
	// Currently we support monitoring an Amazon SageMaker AI Endpoint.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-monitoringinputs
	//
	MonitoringInputs interface{} `field:"optional" json:"monitoringInputs" yaml:"monitoringInputs"`
	// The array of outputs from the monitoring job to be uploaded to Amazon S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-monitoringoutputconfig
	//
	MonitoringOutputConfig interface{} `field:"optional" json:"monitoringOutputConfig" yaml:"monitoringOutputConfig"`
	// Identifies the resources, ML compute instances, and ML storage volumes to deploy for a monitoring job.
	//
	// In distributed processing, you specify more than one instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-monitoringresources
	//
	MonitoringResources interface{} `field:"optional" json:"monitoringResources" yaml:"monitoringResources"`
	// Specifies networking options for an monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-networkconfig
	//
	NetworkConfig interface{} `field:"optional" json:"networkConfig" yaml:"networkConfig"`
	// The Amazon Resource Name (ARN) of an IAM role that Amazon SageMaker AI can assume to perform tasks on your behalf.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-rolearn
	//
	RoleArn interface{} `field:"optional" json:"roleArn" yaml:"roleArn"`
	// Specifies a time limit for how long the monitoring job is allowed to run.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-monitoringschedule-monitoringjobdefinition.html#cfn-sagemaker-monitoringschedule-monitoringjobdefinition-stoppingcondition
	//
	StoppingCondition interface{} `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
}

