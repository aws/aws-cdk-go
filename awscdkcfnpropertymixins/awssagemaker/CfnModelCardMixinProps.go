package awssagemaker

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnModelCardPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//
//   declare const value: any;
//   const cfnModelCardMixinProps: sagemaker.CfnModelCardMixinProps = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html
//
type CfnModelCardMixinProps struct {
	// The content of the model card.
	//
	// Content uses the [model card JSON schema](https://docs.aws.amazon.com/sagemaker/latest/dg/model-cards.html#model-cards-json-schema) .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-content
	//
	Content interface{} `field:"optional" json:"content" yaml:"content"`
	// Information about the user who created or modified one or more of the following:.
	//
	// - Experiment
	// - Trial
	// - Trial component
	// - Lineage group
	// - Project
	// - Model Card.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-createdby
	//
	CreatedBy interface{} `field:"optional" json:"createdBy" yaml:"createdBy"`
	// Information about the user who created or modified an experiment, trial, trial component, lineage group, project, or model card.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-lastmodifiedby
	//
	LastModifiedBy interface{} `field:"optional" json:"lastModifiedBy" yaml:"lastModifiedBy"`
	// The unique name of the model card.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-modelcardname
	//
	ModelCardName *string `field:"optional" json:"modelCardName" yaml:"modelCardName"`
	// The approval status of the model card within your organization.
	//
	// Different organizations might have different criteria for model card review and approval.
	//
	// - `Draft` : The model card is a work in progress.
	// - `PendingReview` : The model card is pending review.
	// - `Approved` : The model card is approved.
	// - `Archived` : The model card is archived. No more updates should be made to the model card, but it can still be exported.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-modelcardstatus
	//
	ModelCardStatus *string `field:"optional" json:"modelCardStatus" yaml:"modelCardStatus"`
	// The security configuration used to protect model card data.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-securityconfig
	//
	SecurityConfig interface{} `field:"optional" json:"securityConfig" yaml:"securityConfig"`
	// Key-value pairs used to manage metadata for the model card.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-modelcard.html#cfn-sagemaker-modelcard-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

