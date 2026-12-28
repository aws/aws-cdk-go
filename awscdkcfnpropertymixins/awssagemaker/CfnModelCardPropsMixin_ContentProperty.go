package awssagemaker


// The content of the model card.
//
// It follows the [model card json schema](https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html#model-cards-json-schema) .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//
//   declare const value: any;
//   const contentProperty: sagemaker.CfnModelCardPropsMixin.ContentProperty = {
//     additionalInformation: {
//       caveatsAndRecommendations: 'caveatsAndRecommendations',
//       customDetails: {
//         customDetailsKey: 'customDetails',
//       },
//       ethicalConsiderations: 'ethicalConsiderations',
//     },
//     businessDetails: {
//       businessProblem: 'businessProblem',
//       businessStakeholders: 'businessStakeholders',
//       lineOfBusiness: 'lineOfBusiness',
//     },
//     evaluationDetails: [{
//       datasets: ['datasets'],
//       evaluationJobArn: 'evaluationJobArn',
//       evaluationObservation: 'evaluationObservation',
//       metadata: {
//         metadataKey: 'metadata',
//       },
//       metricGroups: [{
//         metricData: [{
//           name: 'name',
//           notes: 'notes',
//           type: 'type',
//           value: value,
//           xAxisName: ['xAxisName'],
//           yAxisName: ['yAxisName'],
//         }],
//         name: 'name',
//       }],
//       name: 'name',
//     }],
//     intendedUses: {
//       explanationsForRiskRating: 'explanationsForRiskRating',
//       factorsAffectingModelEfficiency: 'factorsAffectingModelEfficiency',
//       intendedUses: 'intendedUses',
//       purposeOfModel: 'purposeOfModel',
//       riskRating: 'riskRating',
//     },
//     modelOverview: {
//       algorithmType: 'algorithmType',
//       inferenceEnvironment: {
//         containerImage: ['containerImage'],
//       },
//       modelArtifact: ['modelArtifact'],
//       modelCreator: 'modelCreator',
//       modelDescription: 'modelDescription',
//       modelId: 'modelId',
//       modelName: 'modelName',
//       modelOwner: 'modelOwner',
//       modelVersion: 123,
//       problemType: 'problemType',
//     },
//     modelPackageDetails: {
//       approvalDescription: 'approvalDescription',
//       createdBy: {
//         userProfileName: 'userProfileName',
//       },
//       domain: 'domain',
//       inferenceSpecification: {
//         containers: [{
//           image: 'image',
//           modelDataUrl: 'modelDataUrl',
//           nearestModelName: 'nearestModelName',
//         }],
//       },
//       modelApprovalStatus: 'modelApprovalStatus',
//       modelPackageArn: 'modelPackageArn',
//       modelPackageDescription: 'modelPackageDescription',
//       modelPackageGroupName: 'modelPackageGroupName',
//       modelPackageName: 'modelPackageName',
//       modelPackageStatus: 'modelPackageStatus',
//       modelPackageVersion: 123,
//       sourceAlgorithms: [{
//         algorithmName: 'algorithmName',
//         modelDataUrl: 'modelDataUrl',
//       }],
//       task: 'task',
//     },
//     trainingDetails: {
//       objectiveFunction: {
//         function: {
//           condition: 'condition',
//           facet: 'facet',
//           function: 'function',
//         },
//         notes: 'notes',
//       },
//       trainingJobDetails: {
//         hyperParameters: [{
//           name: 'name',
//           value: 'value',
//         }],
//         trainingArn: 'trainingArn',
//         trainingDatasets: ['trainingDatasets'],
//         trainingEnvironment: {
//           containerImage: ['containerImage'],
//         },
//         trainingMetrics: [{
//           name: 'name',
//           notes: 'notes',
//           value: 123,
//         }],
//         userProvidedHyperParameters: [{
//           name: 'name',
//           value: 'value',
//         }],
//         userProvidedTrainingMetrics: [{
//           name: 'name',
//           notes: 'notes',
//           value: 123,
//         }],
//       },
//       trainingObservations: 'trainingObservations',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html
//
type CfnModelCardPropsMixin_ContentProperty struct {
	// Additional information about the model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-additionalinformation
	//
	AdditionalInformation interface{} `field:"optional" json:"additionalInformation" yaml:"additionalInformation"`
	// Information about how the model supports business goals.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-businessdetails
	//
	BusinessDetails interface{} `field:"optional" json:"businessDetails" yaml:"businessDetails"`
	// An overview about the model's evaluation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-evaluationdetails
	//
	EvaluationDetails interface{} `field:"optional" json:"evaluationDetails" yaml:"evaluationDetails"`
	// The intended usage of the model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-intendeduses
	//
	IntendedUses interface{} `field:"optional" json:"intendedUses" yaml:"intendedUses"`
	// An overview about the model.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-modeloverview
	//
	ModelOverview interface{} `field:"optional" json:"modelOverview" yaml:"modelOverview"`
	// Metadata information related to model package version.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-modelpackagedetails
	//
	ModelPackageDetails interface{} `field:"optional" json:"modelPackageDetails" yaml:"modelPackageDetails"`
	// An overview about model training.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-modelcard-content.html#cfn-sagemaker-modelcard-content-trainingdetails
	//
	TrainingDetails interface{} `field:"optional" json:"trainingDetails" yaml:"trainingDetails"`
}

