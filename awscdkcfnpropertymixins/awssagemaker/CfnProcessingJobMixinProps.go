package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnProcessingJobPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnProcessingJobMixinProps: sagemaker.CfnProcessingJobMixinProps = {
//     appSpecification: {
//       containerArguments: ['containerArguments'],
//       containerEntrypoint: ['containerEntrypoint'],
//       imageUri: 'imageUri',
//     },
//     environment: {
//       environmentKey: 'environment',
//     },
//     experimentConfig: {
//       experimentName: 'experimentName',
//       runName: 'runName',
//       trialComponentDisplayName: 'trialComponentDisplayName',
//       trialName: 'trialName',
//     },
//     networkConfig: {
//       enableInterContainerTrafficEncryption: false,
//       enableNetworkIsolation: false,
//       vpcConfig: {
//         securityGroupIds: ['securityGroupIds'],
//         subnets: ['subnets'],
//       },
//     },
//     processingInputs: [{
//       appManaged: false,
//       datasetDefinition: {
//         athenaDatasetDefinition: {
//           catalog: 'catalog',
//           database: 'database',
//           kmsKeyId: 'kmsKeyId',
//           outputCompression: 'outputCompression',
//           outputFormat: 'outputFormat',
//           outputS3Uri: 'outputS3Uri',
//           queryString: 'queryString',
//           workGroup: 'workGroup',
//         },
//         dataDistributionType: 'dataDistributionType',
//         inputMode: 'inputMode',
//         localPath: 'localPath',
//         redshiftDatasetDefinition: {
//           clusterId: 'clusterId',
//           clusterRoleArn: 'clusterRoleArn',
//           database: 'database',
//           dbUser: 'dbUser',
//           kmsKeyId: 'kmsKeyId',
//           outputCompression: 'outputCompression',
//           outputFormat: 'outputFormat',
//           outputS3Uri: 'outputS3Uri',
//           queryString: 'queryString',
//         },
//       },
//       inputName: 'inputName',
//       s3Input: {
//         localPath: 'localPath',
//         s3CompressionType: 's3CompressionType',
//         s3DataDistributionType: 's3DataDistributionType',
//         s3DataType: 's3DataType',
//         s3InputMode: 's3InputMode',
//         s3Uri: 's3Uri',
//       },
//     }],
//     processingJobName: 'processingJobName',
//     processingOutputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       outputs: [{
//         appManaged: false,
//         featureStoreOutput: {
//           featureGroupName: 'featureGroupName',
//         },
//         outputName: 'outputName',
//         s3Output: {
//           localPath: 'localPath',
//           s3UploadMode: 's3UploadMode',
//           s3Uri: 's3Uri',
//         },
//       }],
//     },
//     processingResources: {
//       clusterConfig: {
//         instanceCount: 123,
//         instanceType: 'instanceType',
//         volumeKmsKeyId: 'volumeKmsKeyId',
//         volumeSizeInGb: 123,
//       },
//     },
//     roleArn: 'roleArn',
//     stoppingCondition: {
//       maxRuntimeInSeconds: 123,
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html
//
type CfnProcessingJobMixinProps struct {
	// Configuration to run a processing job in a specified container image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-appspecification
	//
	AppSpecification interface{} `field:"optional" json:"appSpecification" yaml:"appSpecification"`
	// Sets the environment variables in the Docker container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-environment
	//
	Environment interface{} `field:"optional" json:"environment" yaml:"environment"`
	// Associates a SageMaker job as a trial component with an experiment and trial.
	//
	// Specified when you call the [CreateProcessingJob](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_CreateProcessingJob.html) API.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-experimentconfig
	//
	ExperimentConfig interface{} `field:"optional" json:"experimentConfig" yaml:"experimentConfig"`
	// Networking options for a job, such as network traffic encryption between containers, whether to allow inbound and outbound network calls to and from containers, and the VPC subnets and security groups to use for VPC-enabled jobs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-networkconfig
	//
	NetworkConfig interface{} `field:"optional" json:"networkConfig" yaml:"networkConfig"`
	// List of input configurations for the processing job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-processinginputs
	//
	ProcessingInputs interface{} `field:"optional" json:"processingInputs" yaml:"processingInputs"`
	// The name of the processing job.
	//
	// If you don't provide a job name, then a unique name is automatically created for the job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-processingjobname
	//
	ProcessingJobName *string `field:"optional" json:"processingJobName" yaml:"processingJobName"`
	// Contains information about the output location for the compiled model and the target device that the model runs on.
	//
	// `TargetDevice` and `TargetPlatform` are mutually exclusive, so you need to choose one between the two to specify your target device or platform. If you cannot find your device you want to use from the `TargetDevice` list, use `TargetPlatform` to describe the platform of your edge device and `CompilerOptions` if there are specific settings that are required or recommended to use for particular TargetPlatform.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-processingoutputconfig
	//
	ProcessingOutputConfig interface{} `field:"optional" json:"processingOutputConfig" yaml:"processingOutputConfig"`
	// Identifies the resources, ML compute instances, and ML storage volumes to deploy for a processing job.
	//
	// In distributed training, you specify more than one instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-processingresources
	//
	ProcessingResources interface{} `field:"optional" json:"processingResources" yaml:"processingResources"`
	// The ARN of the role used to create the processing job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-rolearn
	//
	RoleArn *string `field:"optional" json:"roleArn" yaml:"roleArn"`
	// Configures conditions under which the processing job should be stopped, such as how long the processing job has been running.
	//
	// After the condition is met, the processing job is stopped.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-stoppingcondition
	//
	StoppingCondition interface{} `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
	// An array of key-value pairs.
	//
	// For more information, see [Using Cost Allocation Tags](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/cost-alloc-tags.html#allocation-whatURL) in the *AWS Billing and Cost Management User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html#cfn-sagemaker-processingjob-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

