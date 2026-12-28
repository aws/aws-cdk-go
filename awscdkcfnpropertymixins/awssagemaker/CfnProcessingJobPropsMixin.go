package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// An Amazon SageMaker processing job that is used to analyze data and evaluate models.
//
// For more information, see [Process Data and Evaluate Models](https://docs.aws.amazon.com/sagemaker/latest/dg/processing-job.html) .
//
// Also, note the following details specific to processing jobs created using CloudFormation stacks:
//
// - When you delete a CloudFormation stack with a processing job resource, the processing job is stopped using the [StopProcessingJob](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_StopProcessingJob.html) API but not deleted. Any tags associated with the processing job are deleted using the [DeleteTags](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_DeleteTags.html) API.
// - If any part of your CloudFormation stack deployment fails and a rollback initiates, processing jobs with a specified `ProcessingJobName` value might cause the stack to become stuck in a failed state. This occurs because during a rollback, CloudFormation attempts to recreate the stack resources. Processing job names must be unique, so when CloudFormation attempts to recreate a processing job using the already defined name, this results in an `AlreadyExists` error. To prevent this, we recommend that you don't specify the optional `ProcessingJobName` property, thereby allowing SageMaker to auto-generate a unique name for your processing job. This ensures successful stack rollbacks when necessary. If you must use custom job names, you have to manually modify the `ProcessingJobName` and redeploy the stack to recover from a failed rollback.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnProcessingJobPropsMixin = new sagemaker.CfnProcessingJobPropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-processingjob.html
//
type CfnProcessingJobPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnProcessingJobMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnProcessingJobPropsMixin
type jsiiProxy_CfnProcessingJobPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnProcessingJobPropsMixin) Props() *CfnProcessingJobMixinProps {
	var returns *CfnProcessingJobMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnProcessingJobPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::ProcessingJob`.
func NewCfnProcessingJobPropsMixin(props *CfnProcessingJobMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnProcessingJobPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnProcessingJobPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnProcessingJobPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnProcessingJobPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::ProcessingJob`.
func NewCfnProcessingJobPropsMixin_Override(c CfnProcessingJobPropsMixin, props *CfnProcessingJobMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnProcessingJobPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnProcessingJobPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnProcessingJobPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnProcessingJobPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnProcessingJobPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnProcessingJobPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnProcessingJobPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnProcessingJobPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

