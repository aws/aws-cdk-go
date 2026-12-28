package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetSemanticMetadataProperty: quicksight.CfnDataSetPropsMixin.DataSetSemanticMetadataProperty = {
//     customInstructions: [{
//       inlineCustomInstruction: {
//         instructionText: 'instructionText',
//         uploadedDocumentMetadata: {
//           name: 'name',
//         },
//       },
//     }],
//     description: {
//       text: 'text',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetsemanticmetadata.html
//
type CfnDataSetPropsMixin_DataSetSemanticMetadataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetsemanticmetadata.html#cfn-quicksight-dataset-datasetsemanticmetadata-custominstructions
	//
	CustomInstructions interface{} `field:"optional" json:"customInstructions" yaml:"customInstructions"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetsemanticmetadata.html#cfn-quicksight-dataset-datasetsemanticmetadata-description
	//
	Description interface{} `field:"optional" json:"description" yaml:"description"`
}

