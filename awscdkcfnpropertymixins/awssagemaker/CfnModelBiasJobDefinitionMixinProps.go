package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnModelBiasJobDefinitionPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnModelBiasJobDefinitionMixinProps: sagemaker.CfnModelBiasJobDefinitionMixinProps = {
//     endpointName: 'endpointName',
//     jobDefinitionName: 'jobDefinitionName',
//     jobResources: {
//       clusterConfig: {
//         instanceCount: 123,
//         instanceType: 'instanceType',
//         volumeKmsKeyId: 'volumeKmsKeyId',
//         volumeSizeInGb: 123,
//       },
//     },
//     modelBiasAppSpecification: {
//       configUri: 'configUri',
//       environment: {
//         environmentKey: 'environment',
//       },
//       imageUri: 'imageUri',
//     },
//     modelBiasBaselineConfig: {
//       baseliningJobName: 'baseliningJobName',
//       constraintsResource: {
//         s3Uri: 's3Uri',
//       },
//     },
//     modelBiasJobInput: {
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
//         endTimeOffset: 'endTimeOffset',
//         featuresAttribute: 'featuresAttribute',
//         inferenceAttribute: 'inferenceAttribute',
//         localPath: 'localPath',
//         probabilityAttribute: 'probabilityAttribute',
//         probabilityThresholdAttribute: 123,
//         s3DataDistributionType: 's3DataDistributionType',
//         s3InputMode: 's3InputMode',
//         startTimeOffset: 'startTimeOffset',
//       },
//       endpointInput: {
//         endpointName: 'endpointName',
//         endTimeOffset: 'endTimeOffset',
//         featuresAttribute: 'featuresAttribute',
//         inferenceAttribute: 'inferenceAttribute',
//         localPath: 'localPath',
//         probabilityAttribute: 'probabilityAttribute',
//         probabilityThresholdAttribute: 123,
//         s3DataDistributionType: 's3DataDistributionType',
//         s3InputMode: 's3InputMode',
//         startTimeOffset: 'startTimeOffset',
//       },
//       groundTruthS3Input: {
//         s3Uri: 's3Uri',
//       },
//     },
//     modelBiasJobOutputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       monitoringOutputs: [{
//         s3Output: {
//           localPath: 'localPath',
//           s3UploadMode: 's3UploadMode',
//           s3Uri: 's3Uri',
//         },
//       }],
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
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html
//
type CfnModelBiasJobDefinitionMixinProps struct {
	// The name of the endpoint used to run the monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-endpointname
	//
	EndpointName *string `field:"optional" json:"endpointName" yaml:"endpointName"`
	// The name of the bias job definition.
	//
	// The name must be unique within an AWS Region in the AWS account.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-jobdefinitionname
	//
	JobDefinitionName *string `field:"optional" json:"jobDefinitionName" yaml:"jobDefinitionName"`
	// Identifies the resources to deploy for a monitoring job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-jobresources
	//
	JobResources interface{} `field:"optional" json:"jobResources" yaml:"jobResources"`
	// Configures the model bias job to run a specified Docker container image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasappspecification
	//
	ModelBiasAppSpecification interface{} `field:"optional" json:"modelBiasAppSpecification" yaml:"modelBiasAppSpecification"`
	// The baseline configuration for a model bias job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasbaselineconfig
	//
	ModelBiasBaselineConfig interface{} `field:"optional" json:"modelBiasBaselineConfig" yaml:"modelBiasBaselineConfig"`
	// Inputs for the model bias job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasjobinput
	//
	ModelBiasJobInput interface{} `field:"optional" json:"modelBiasJobInput" yaml:"modelBiasJobInput"`
	// The output configuration for monitoring jobs.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-modelbiasjoboutputconfig
	//
	ModelBiasJobOutputConfig interface{} `field:"optional" json:"modelBiasJobOutputConfig" yaml:"modelBiasJobOutputConfig"`
	// Networking options for a model bias job.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-networkconfig
	//
	NetworkConfig interface{} `field:"optional" json:"networkConfig" yaml:"networkConfig"`
	// The Amazon Resource Name (ARN) of an IAM role that Amazon SageMaker can assume to perform tasks on your behalf.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-rolearn
	//
	RoleArn interface{} `field:"optional" json:"roleArn" yaml:"roleArn"`
	// A time limit for how long the monitoring job is allowed to run before stopping.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-stoppingcondition
	//
	StoppingCondition interface{} `field:"optional" json:"stoppingCondition" yaml:"stoppingCondition"`
	// An array of key-value pairs to apply to this resource.
	//
	// For more information, see [Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html#cfn-sagemaker-modelbiasjobdefinition-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

