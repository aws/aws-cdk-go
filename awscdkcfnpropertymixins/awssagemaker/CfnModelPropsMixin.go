package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// The `AWS::SageMaker::Model` resource to create a model to host at an Amazon SageMaker endpoint.
//
// For more information, see [Deploying a Model on Amazon SageMaker Hosting Services](https://docs.aws.amazon.com/sagemaker/latest/dg/how-it-works-hosting.html) in the *Amazon SageMaker Developer Guide* .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const environment: any;
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   const cfnModelPropsMixin = new sagemaker.CfnModelPropsMixin({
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
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-model.html
//
type CfnModelPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnModelMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnModelPropsMixin
type jsiiProxy_CfnModelPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnModelPropsMixin) Props() *CfnModelMixinProps {
	var returns *CfnModelMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnModelPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::Model`.
func NewCfnModelPropsMixin(props *CfnModelMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnModelPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnModelPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnModelPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::Model`.
func NewCfnModelPropsMixin_Override(c CfnModelPropsMixin, props *CfnModelMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnModelPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnModelPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnModelPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnModelPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnModelPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

