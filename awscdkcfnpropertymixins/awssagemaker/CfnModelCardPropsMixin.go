package awssagemaker

import (
	_init_ "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/jsii"
	_jsii_ "github.com/aws/jsii-runtime-go/runtime"

	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2"
	"github.com/aws/aws-cdk-go/awscdkcfnpropertymixins/v2/awssagemaker/internal"
	"github.com/aws/constructs-go/constructs/v10"
)

// Creates an Amazon SageMaker Model Card.
//
// For information about how to use model cards, see [Amazon SageMaker Model Card](https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   import * as cdk from 'aws-cdk-lib';
//
//   declare const mergeStrategy: cdk.IMergeStrategy;
//   declare const value: any;
//   const cfnModelCardPropsMixin = new sagemaker.CfnModelCardPropsMixin({
//     content: {
//       additionalInformation: {
//         caveatsAndRecommendations: 'caveatsAndRecommendations',
//         customDetails: {
//           customDetailsKey: 'customDetails',
//         },
//         ethicalConsiderations: 'ethicalConsiderations',
//       },
//       businessDetails: {
//         businessProblem: 'businessProblem',
//         businessStakeholders: 'businessStakeholders',
//         lineOfBusiness: 'lineOfBusiness',
//       },
//       evaluationDetails: [{
//         datasets: ['datasets'],
//         evaluationJobArn: 'evaluationJobArn',
//         evaluationObservation: 'evaluationObservation',
//         metadata: {
//           metadataKey: 'metadata',
//         },
//         metricGroups: [{
//           metricData: [{
//             name: 'name',
//             notes: 'notes',
//             type: 'type',
//             value: value,
//             xAxisName: ['xAxisName'],
//             yAxisName: ['yAxisName'],
//           }],
//           name: 'name',
//         }],
//         name: 'name',
//       }],
//       intendedUses: {
//         explanationsForRiskRating: 'explanationsForRiskRating',
//         factorsAffectingModelEfficiency: 'factorsAffectingModelEfficiency',
//         intendedUses: 'intendedUses',
//         purposeOfModel: 'purposeOfModel',
//         riskRating: 'riskRating',
//       },
//       modelOverview: {
//         algorithmType: 'algorithmType',
//         inferenceEnvironment: {
//           containerImage: ['containerImage'],
//         },
//         modelArtifact: ['modelArtifact'],
//         modelCreator: 'modelCreator',
//         modelDescription: 'modelDescription',
//         modelId: 'modelId',
//         modelName: 'modelName',
//         modelOwner: 'modelOwner',
//         modelVersion: 123,
//         problemType: 'problemType',
//       },
//       modelPackageDetails: {
//         approvalDescription: 'approvalDescription',
//         createdBy: {
//           userProfileName: 'userProfileName',
//         },
//         domain: 'domain',
//         inferenceSpecification: {
//           containers: [{
//             image: 'image',
//             modelDataUrl: 'modelDataUrl',
//             nearestModelName: 'nearestModelName',
//           }],
//         },
//         modelApprovalStatus: 'modelApprovalStatus',
//         modelPackageArn: 'modelPackageArn',
//         modelPackageDescription: 'modelPackageDescription',
//         modelPackageGroupName: 'modelPackageGroupName',
//         modelPackageName: 'modelPackageName',
//         modelPackageStatus: 'modelPackageStatus',
//         modelPackageVersion: 123,
//         sourceAlgorithms: [{
//           algorithmName: 'algorithmName',
//           modelDataUrl: 'modelDataUrl',
//         }],
//         task: 'task',
//       },
//       trainingDetails: {
//         objectiveFunction: {
//           function: {
//             condition: 'condition',
//             facet: 'facet',
//             function: 'function',
//           },
//           notes: 'notes',
//         },
//         trainingJobDetails: {
//           hyperParameters: [{
//             name: 'name',
//             value: 'value',
//           }],
//           trainingArn: 'trainingArn',
//           trainingDatasets: ['trainingDatasets'],
//           trainingEnvironment: {
//             containerImage: ['containerImage'],
//           },
//           trainingMetrics: [{
//             name: 'name',
//             notes: 'notes',
//             value: 123,
//           }],
//           userProvidedHyperParameters: [{
//             name: 'name',
//             value: 'value',
//           }],
//           userProvidedTrainingMetrics: [{
//             name: 'name',
//             notes: 'notes',
//             value: 123,
//           }],
//         },
//         trainingObservations: 'trainingObservations',
//       },
//     },
//     createdBy: {
//       domainId: 'domainId',
//       userProfileArn: 'userProfileArn',
//       userProfileName: 'userProfileName',
//     },
//     lastModifiedBy: {
//       domainId: 'domainId',
//       userProfileArn: 'userProfileArn',
//       userProfileName: 'userProfileName',
//     },
//     modelCardName: 'modelCardName',
//     modelCardStatus: 'modelCardStatus',
//     securityConfig: {
//       kmsKeyId: 'kmsKeyId',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   }, /* all optional props */ {
//     strategy: mergeStrategy,
//   });
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html
//
type CfnModelCardPropsMixin interface {
	awscdk.Mixin
	constructs.IMixin
	Props() *CfnModelCardMixinProps
	Strategy() awscdk.IMergeStrategy
	// Apply the mixin properties to the construct.
	ApplyTo(construct constructs.IConstruct)
	// Check if this mixin supports the given construct.
	Supports(construct constructs.IConstruct) *bool
}

// The jsii proxy struct for CfnModelCardPropsMixin
type jsiiProxy_CfnModelCardPropsMixin struct {
	internal.Type__awscdkMixin
	internal.Type__constructsIMixin
}

func (j *jsiiProxy_CfnModelCardPropsMixin) Props() *CfnModelCardMixinProps {
	var returns *CfnModelCardMixinProps
	_jsii_.Get(
		j,
		"props",
		&returns,
	)
	return returns
}

func (j *jsiiProxy_CfnModelCardPropsMixin) Strategy() awscdk.IMergeStrategy {
	var returns awscdk.IMergeStrategy
	_jsii_.Get(
		j,
		"strategy",
		&returns,
	)
	return returns
}


// Create a mixin to apply properties to `AWS::SageMaker::ModelCard`.
func NewCfnModelCardPropsMixin(props *CfnModelCardMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) CfnModelCardPropsMixin {
	_init_.Initialize()

	if err := validateNewCfnModelCardPropsMixinParameters(props, options); err != nil {
		panic(err)
	}
	j := jsiiProxy_CfnModelCardPropsMixin{}

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelCardPropsMixin",
		[]interface{}{props, options},
		&j,
	)

	return &j
}

// Create a mixin to apply properties to `AWS::SageMaker::ModelCard`.
func NewCfnModelCardPropsMixin_Override(c CfnModelCardPropsMixin, props *CfnModelCardMixinProps, options *awscdkcfnpropertymixins.CfnPropertyMixinOptions) {
	_init_.Initialize()

	_jsii_.Create(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelCardPropsMixin",
		[]interface{}{props, options},
		c,
	)
}

// Checks if `x` is a Mixin.
//
// Returns: true if `x` is an object created from a class which extends `Mixin`.
func CfnModelCardPropsMixin_IsMixin(x interface{}) *bool {
	_init_.Initialize()

	if err := validateCfnModelCardPropsMixin_IsMixinParameters(x); err != nil {
		panic(err)
	}
	var returns *bool

	_jsii_.StaticInvoke(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelCardPropsMixin",
		"isMixin",
		[]interface{}{x},
		&returns,
	)

	return returns
}

func CfnModelCardPropsMixin_CFN_PROPERTY_KEYS() *[]*string {
	_init_.Initialize()
	var returns *[]*string
	_jsii_.StaticGet(
		"@aws-cdk/cfn-property-mixins.aws_sagemaker.CfnModelCardPropsMixin",
		"CFN_PROPERTY_KEYS",
		&returns,
	)
	return returns
}

func (c *jsiiProxy_CfnModelCardPropsMixin) ApplyTo(construct constructs.IConstruct) {
	if err := c.validateApplyToParameters(construct); err != nil {
		panic(err)
	}
	_jsii_.InvokeVoid(
		c,
		"applyTo",
		[]interface{}{construct},
	)
}

func (c *jsiiProxy_CfnModelCardPropsMixin) Supports(construct constructs.IConstruct) *bool {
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

