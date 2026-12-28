package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnModelPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//
//   declare const environment: any;
//   const cfnModelMixinProps: sagemaker.CfnModelMixinProps = {
//     containers: [{
//       containerHostname: 'containerHostname',
//       environment: environment,
//       image: 'image',
//       imageConfig: {
//         repositoryAccessMode: 'repositoryAccessMode',
//         repositoryAuthConfig: {
//           repositoryCredentialsProviderArn: 'repositoryCredentialsProviderArn',
//         },
//       },
//       inferenceSpecificationName: 'inferenceSpecificationName',
//       mode: 'mode',
//       modelDataSource: {
//         s3DataSource: {
//           compressionType: 'compressionType',
//           hubAccessConfig: {
//             hubContentArn: 'hubContentArn',
//           },
//           modelAccessConfig: {
//             acceptEula: false,
//           },
//           s3DataType: 's3DataType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelDataUrl: 'modelDataUrl',
//       modelPackageName: 'modelPackageName',
//       multiModelConfig: {
//         modelCacheSetting: 'modelCacheSetting',
//       },
//     }],
//     enableNetworkIsolation: false,
//     executionRoleArn: 'executionRoleArn',
//     inferenceExecutionConfig: {
//       mode: 'mode',
//     },
//     modelName: 'modelName',
//     primaryContainer: {
//       containerHostname: 'containerHostname',
//       environment: environment,
//       image: 'image',
//       imageConfig: {
//         repositoryAccessMode: 'repositoryAccessMode',
//         repositoryAuthConfig: {
//           repositoryCredentialsProviderArn: 'repositoryCredentialsProviderArn',
//         },
//       },
//       inferenceSpecificationName: 'inferenceSpecificationName',
//       mode: 'mode',
//       modelDataSource: {
//         s3DataSource: {
//           compressionType: 'compressionType',
//           hubAccessConfig: {
//             hubContentArn: 'hubContentArn',
//           },
//           modelAccessConfig: {
//             acceptEula: false,
//           },
//           s3DataType: 's3DataType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelDataUrl: 'modelDataUrl',
//       modelPackageName: 'modelPackageName',
//       multiModelConfig: {
//         modelCacheSetting: 'modelCacheSetting',
//       },
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     vpcConfig: {
//       securityGroupIds: ['securityGroupIds'],
//       subnets: ['subnets'],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html
//
type CfnModelMixinProps struct {
	// Specifies the containers in the inference pipeline.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-containers
	//
	Containers interface{} `field:"optional" json:"containers" yaml:"containers"`
	// Isolates the model container.
	//
	// No inbound or outbound network calls can be made to or from the model container.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-enablenetworkisolation
	//
	EnableNetworkIsolation interface{} `field:"optional" json:"enableNetworkIsolation" yaml:"enableNetworkIsolation"`
	// The Amazon Resource Name (ARN) of the IAM role that SageMaker can assume to access model artifacts and docker image for deployment on ML compute instances or for batch transform jobs.
	//
	// Deploying on ML compute instances is part of model hosting. For more information, see [SageMaker Roles](https://docs.aws.amazon.com/sagemaker/latest/dg/sagemaker-roles.html) .
	//
	// > To be able to pass this role to SageMaker, the caller of this API must have the `iam:PassRole` permission.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-executionrolearn
	//
	ExecutionRoleArn *string `field:"optional" json:"executionRoleArn" yaml:"executionRoleArn"`
	// Specifies details of how containers in a multi-container endpoint are called.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-inferenceexecutionconfig
	//
	InferenceExecutionConfig interface{} `field:"optional" json:"inferenceExecutionConfig" yaml:"inferenceExecutionConfig"`
	// The name of the new model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-modelname
	//
	ModelName *string `field:"optional" json:"modelName" yaml:"modelName"`
	// The location of the primary docker image containing inference code, associated artifacts, and custom environment map that the inference code uses when the model is deployed for predictions.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-primarycontainer
	//
	PrimaryContainer interface{} `field:"optional" json:"primaryContainer" yaml:"primaryContainer"`
	// A list of key-value pairs to apply to this resource.
	//
	// For more information, see [Resource Tag](https://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-resource-tags.html) and [Using Cost Allocation Tags](https://docs.aws.amazon.com/awsaccountbilling/latest/aboutv2/cost-alloc-tags.html#allocation-what) in the *AWS Billing and Cost Management User Guide* .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// A [VpcConfig](https://docs.aws.amazon.com/sagemaker/latest/dg/API_VpcConfig.html) object that specifies the VPC that you want your model to connect to. Control access to and from your model container by configuring the VPC. `VpcConfig` is used in hosting services and in batch transform. For more information, see [Protect Endpoints by Using an Amazon Virtual Private Cloud](https://docs.aws.amazon.com/sagemaker/latest/dg/host-vpc.html) and [Protect Data in Batch Transform Jobs by Using an Amazon Virtual Private Cloud](https://docs.aws.amazon.com/sagemaker/latest/dg/batch-vpc.html) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html#cfn-sagemaker-model-vpcconfig
	//
	VpcConfig interface{} `field:"optional" json:"vpcConfig" yaml:"vpcConfig"`
}

