package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates a definition for a job that monitors data quality and drift.
//
// For information about model monitor, see [Amazon SageMaker AI Model Monitor](https://docs.aws.amazon.com/sagemaker/latest/dg/model-monitor.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnDataQualityJobDefinitionPropsMixin = new sagemaker.CfnDataQualityJobDefinitionPropsMixin({
//     dataQualityAppSpecification: {
//       containerArguments: ['containerArguments'],
//       containerEntrypoint: ['containerEntrypoint'],
//       environment: {
//         environmentKey: 'environment',
//       },
//       imageUri: 'imageUri',
//       postAnalyticsProcessorSourceUri: 'postAnalyticsProcessorSourceUri',
//       recordPreprocessorSourceUri: 'recordPreprocessorSourceUri',
//     },
//     dataQualityBaselineConfig: {
//       baseliningJobName: 'baseliningJobName',
//       constraintsResource: {
//         s3Uri: 's3Uri',
//       },
//       statisticsResource: {
//         s3Uri: 's3Uri',
//       },
//     },
//     dataQualityJobInput: {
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
//     },
//     dataQualityJobOutputConfig: {
//       kmsKeyId: 'kmsKeyId',
//       monitoringOutputs: [{
//         s3Output: {
//           localPath: 'localPath',
//           s3UploadMode: 's3UploadMode',
//           s3Uri: 's3Uri',
//         },
//       }],
//     },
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-dataqualityjobdefinition.html
//
type CfnDataQualityJobDefinitionPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnDataQualityJobDefinitionMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnDataQualityJobDefinitionPropsMixin
type jsiiProxy_CfnDataQualityJobDefinitionPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnDataQualityJobDefinitionPropsMixin) Props() *CfnDataQualityJobDefinitionMixinProps {
	var returns *CfnDataQualityJobDefinitionMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnDataQualityJobDefinitionPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::DataQualityJobDefinition`.
func NewCfnDataQualityJobDefinitionPropsMixin(props *CfnDataQualityJobDefinitionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnDataQualityJobDefinitionPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnDataQualityJobDefinitionPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnDataQualityJobDefinitionPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDataQualityJobDefinitionPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::DataQualityJobDefinition`.
func NewCfnDataQualityJobDefinitionPropsMixin_Override(c CfnDataQualityJobDefinitionPropsMixin, props *CfnDataQualityJobDefinitionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDataQualityJobDefinitionPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnDataQualityJobDefinitionPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnDataQualityJobDefinitionPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDataQualityJobDefinitionPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnDataQualityJobDefinitionPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnDataQualityJobDefinitionPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnDataQualityJobDefinitionPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnDataQualityJobDefinitionPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

