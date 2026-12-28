package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates the definition for a model bias job.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnModelBiasJobDefinitionPropsMixin = new sagemaker.CfnModelBiasJobDefinitionPropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelbiasjobdefinition.html
//
type CfnModelBiasJobDefinitionPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnModelBiasJobDefinitionMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnModelBiasJobDefinitionPropsMixin
type jsiiProxy_CfnModelBiasJobDefinitionPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnModelBiasJobDefinitionPropsMixin) Props() *CfnModelBiasJobDefinitionMixinProps {
	var returns *CfnModelBiasJobDefinitionMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnModelBiasJobDefinitionPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::ModelBiasJobDefinition`.
func NewCfnModelBiasJobDefinitionPropsMixin(props *CfnModelBiasJobDefinitionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnModelBiasJobDefinitionPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnModelBiasJobDefinitionPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnModelBiasJobDefinitionPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelBiasJobDefinitionPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::ModelBiasJobDefinition`.
func NewCfnModelBiasJobDefinitionPropsMixin_Override(c CfnModelBiasJobDefinitionPropsMixin, props *CfnModelBiasJobDefinitionMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelBiasJobDefinitionPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnModelBiasJobDefinitionPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnModelBiasJobDefinitionPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelBiasJobDefinitionPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnModelBiasJobDefinitionPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelBiasJobDefinitionPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnModelBiasJobDefinitionPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnModelBiasJobDefinitionPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

