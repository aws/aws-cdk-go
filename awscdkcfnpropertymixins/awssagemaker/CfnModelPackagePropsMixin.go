package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// A container for your trained model that can be deployed for SageMaker inference.
//
// This can include inference code, artifacts, and metadata. The model package type can be one of the following.
//
// - Versioned model: A part of a model package group in Model Registry.
// - Unversioned model: Not part of a model package group and used in AWS Marketplace.
//
// For more information, see [`CreateModelPackage`](https://docs.aws.amazon.com/sagemaker/latest/APIReference/API_CreateModelPackage.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const modelInput: any;
//   const cfnModelPackagePropsMixin = new sagemaker.CfnModelPackagePropsMixin({
//     additionalInferenceSpecifications: [{
//       containers: [{
//         containerHostname: 'containerHostname',
//         environment: {
//           environmentKey: 'environment',
//         },
//         framework: 'framework',
//         frameworkVersion: 'frameworkVersion',
//         image: 'image',
//         imageDigest: 'imageDigest',
//         modelDataSource: {
//           s3DataSource: {
//             compressionType: 'compressionType',
//             modelAccessConfig: {
//               acceptEula: false,
//             },
//             s3DataType: 's3DataType',
//             s3Uri: 's3Uri',
//           },
//         },
//         modelDataUrl: 'modelDataUrl',
//         modelInput: modelInput,
//         nearestModelName: 'nearestModelName',
//       }],
//       description: 'description',
//       name: 'name',
//       supportedContentTypes: ['supportedContentTypes'],
//       supportedRealtimeInferenceInstanceTypes: ['supportedRealtimeInferenceInstanceTypes'],
//       supportedResponseMimeTypes: ['supportedResponseMimeTypes'],
//       supportedTransformInstanceTypes: ['supportedTransformInstanceTypes'],
//     }],
//     additionalInferenceSpecificationsToAdd: [{
//       containers: [{
//         containerHostname: 'containerHostname',
//         environment: {
//           environmentKey: 'environment',
//         },
//         framework: 'framework',
//         frameworkVersion: 'frameworkVersion',
//         image: 'image',
//         imageDigest: 'imageDigest',
//         modelDataSource: {
//           s3DataSource: {
//             compressionType: 'compressionType',
//             modelAccessConfig: {
//               acceptEula: false,
//             },
//             s3DataType: 's3DataType',
//             s3Uri: 's3Uri',
//           },
//         },
//         modelDataUrl: 'modelDataUrl',
//         modelInput: modelInput,
//         nearestModelName: 'nearestModelName',
//       }],
//       description: 'description',
//       name: 'name',
//       supportedContentTypes: ['supportedContentTypes'],
//       supportedRealtimeInferenceInstanceTypes: ['supportedRealtimeInferenceInstanceTypes'],
//       supportedResponseMimeTypes: ['supportedResponseMimeTypes'],
//       supportedTransformInstanceTypes: ['supportedTransformInstanceTypes'],
//     }],
//     approvalDescription: 'approvalDescription',
//     certifyForMarketplace: false,
//     clientToken: 'clientToken',
//     customerMetadataProperties: {
//       customerMetadataPropertiesKey: 'customerMetadataProperties',
//     },
//     domain: 'domain',
//     driftCheckBaselines: {
//       bias: {
//         configFile: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         postTrainingConstraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         preTrainingConstraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       explainability: {
//         configFile: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         constraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelDataQuality: {
//         constraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         statistics: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelQuality: {
//         constraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         statistics: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//     },
//     inferenceSpecification: {
//       containers: [{
//         containerHostname: 'containerHostname',
//         environment: {
//           environmentKey: 'environment',
//         },
//         framework: 'framework',
//         frameworkVersion: 'frameworkVersion',
//         image: 'image',
//         imageDigest: 'imageDigest',
//         modelDataSource: {
//           s3DataSource: {
//             compressionType: 'compressionType',
//             modelAccessConfig: {
//               acceptEula: false,
//             },
//             s3DataType: 's3DataType',
//             s3Uri: 's3Uri',
//           },
//         },
//         modelDataUrl: 'modelDataUrl',
//         modelInput: modelInput,
//         nearestModelName: 'nearestModelName',
//       }],
//       supportedContentTypes: ['supportedContentTypes'],
//       supportedRealtimeInferenceInstanceTypes: ['supportedRealtimeInferenceInstanceTypes'],
//       supportedResponseMimeTypes: ['supportedResponseMimeTypes'],
//       supportedTransformInstanceTypes: ['supportedTransformInstanceTypes'],
//     },
//     lastModifiedTime: 'lastModifiedTime',
//     metadataProperties: {
//       commitId: 'commitId',
//       generatedBy: 'generatedBy',
//       projectId: 'projectId',
//       repository: 'repository',
//     },
//     modelApprovalStatus: 'modelApprovalStatus',
//     modelCard: {
//       modelCardContent: 'modelCardContent',
//       modelCardStatus: 'modelCardStatus',
//     },
//     modelMetrics: {
//       bias: {
//         postTrainingReport: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         preTrainingReport: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         report: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       explainability: {
//         report: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelDataQuality: {
//         constraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         statistics: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//       modelQuality: {
//         constraints: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//         statistics: {
//           contentDigest: 'contentDigest',
//           contentType: 'contentType',
//           s3Uri: 's3Uri',
//         },
//       },
//     },
//     modelPackageDescription: 'modelPackageDescription',
//     modelPackageGroupName: 'modelPackageGroupName',
//     modelPackageName: 'modelPackageName',
//     modelPackageStatusDetails: {
//       validationStatuses: [{
//         failureReason: 'failureReason',
//         name: 'name',
//         status: 'status',
//       }],
//     },
//     modelPackageVersion: 123,
//     samplePayloadUrl: 'samplePayloadUrl',
//     securityConfig: {
//       kmsKeyId: 'kmsKeyId',
//     },
//     skipModelValidation: 'skipModelValidation',
//     sourceAlgorithmSpecification: {
//       sourceAlgorithms: [{
//         algorithmName: 'algorithmName',
//         modelDataUrl: 'modelDataUrl',
//       }],
//     },
//     sourceUri: 'sourceUri',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     task: 'task',
//     validationSpecification: {
//       validationProfiles: [{
//         profileName: 'profileName',
//         transformJobDefinition: {
//           batchStrategy: 'batchStrategy',
//           environment: {
//             environmentKey: 'environment',
//           },
//           maxConcurrentTransforms: 123,
//           maxPayloadInMb: 123,
//           transformInput: {
//             compressionType: 'compressionType',
//             contentType: 'contentType',
//             dataSource: {
//               s3DataSource: {
//                 s3DataType: 's3DataType',
//                 s3Uri: 's3Uri',
//               },
//             },
//             splitType: 'splitType',
//           },
//           transformOutput: {
//             accept: 'accept',
//             assembleWith: 'assembleWith',
//             kmsKeyId: 'kmsKeyId',
//             s3OutputPath: 's3OutputPath',
//           },
//           transformResources: {
//             instanceCount: 123,
//             instanceType: 'instanceType',
//             volumeKmsKeyId: 'volumeKmsKeyId',
//           },
//         },
//       }],
//       validationRole: 'validationRole',
//     },
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelpackage.html
//
type CfnModelPackagePropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnModelPackageMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnModelPackagePropsMixin
type jsiiProxy_CfnModelPackagePropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnModelPackagePropsMixin) Props() *CfnModelPackageMixinProps {
	var returns *CfnModelPackageMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnModelPackagePropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::ModelPackage`.
func NewCfnModelPackagePropsMixin(props *CfnModelPackageMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnModelPackagePropsMixin {
	_init_.Initialize()

	if err := validateNewCfnModelPackagePropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnModelPackagePropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPackagePropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::ModelPackage`.
func NewCfnModelPackagePropsMixin_Override(c CfnModelPackagePropsMixin, props *CfnModelPackageMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPackagePropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnModelPackagePropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnModelPackagePropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPackagePropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnModelPackagePropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelPackagePropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnModelPackagePropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnModelPackagePropsMixin) Supports(construct constructs.IConstruct) *bool {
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

