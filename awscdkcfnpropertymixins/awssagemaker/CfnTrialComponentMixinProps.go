package awssagemaker


// Properties for CfnTrialComponentPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const cfnTrialComponentMixinProps: sagemaker.CfnTrialComponentMixinProps = {
//     displayName: 'displayName',
//     inputArtifacts: {
//       inputArtifactsKey: {
//         mediaType: 'mediaType',
//         value: 'value',
//       },
//     },
//     metadataProperties: {
//       commitId: 'commitId',
//       generatedBy: 'generatedBy',
//       projectId: 'projectId',
//       repository: 'repository',
//     },
//     outputArtifacts: {
//       outputArtifactsKey: {
//         mediaType: 'mediaType',
//         value: 'value',
//       },
//     },
//     parameters: {
//       parametersKey: {
//         numberValue: 123,
//         stringValue: 'stringValue',
//       },
//     },
//     status: {
//       message: 'message',
//       primaryStatus: 'primaryStatus',
//     },
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//     trialComponentName: 'trialComponentName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html
//
type CfnTrialComponentMixinProps struct {
	// The name of the component as displayed.
	//
	// If DisplayName isn't specified, TrialComponentName is displayed.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-displayname
	//
	DisplayName *string `field:"optional" json:"displayName" yaml:"displayName"`
	// The input artifacts for the component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-inputartifacts
	//
	InputArtifacts interface{} `field:"optional" json:"inputArtifacts" yaml:"inputArtifacts"`
	// Metadata properties of the tracking entity, trial, or trial component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-metadataproperties
	//
	MetadataProperties interface{} `field:"optional" json:"metadataProperties" yaml:"metadataProperties"`
	// The output artifacts for the component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-outputartifacts
	//
	OutputArtifacts interface{} `field:"optional" json:"outputArtifacts" yaml:"outputArtifacts"`
	// The hyperparameters for the component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-parameters
	//
	Parameters interface{} `field:"optional" json:"parameters" yaml:"parameters"`
	// The status of the trial component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-status
	//
	Status interface{} `field:"optional" json:"status" yaml:"status"`
	// A list of tags to associate with the trial component.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-tags
	//
	Tags *[]*CfnTrialComponentPropsMixin_TagsItemsProperty `field:"optional" json:"tags" yaml:"tags"`
	// The name of the trial component.
	//
	// Must be unique in your AWS account and is not case-sensitive.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-sagemaker-trialcomponent.html#cfn-sagemaker-trialcomponent-trialcomponentname
	//
	TrialComponentName *string `field:"optional" json:"trialComponentName" yaml:"trialComponentName"`
}

