package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const customInstructionProperty: quicksight.CfnDataSetPropsMixin.CustomInstructionProperty = {
//     inlineCustomInstruction: {
//       instructionText: 'instructionText',
//       uploadedDocumentMetadata: {
//         name: 'name',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-custominstruction.html
//
type CfnDataSetPropsMixin_CustomInstructionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-custominstruction.html#cfn-quicksight-dataset-custominstruction-inlinecustominstruction
	//
	InlineCustomInstruction interface{} `field:"optional" json:"inlineCustomInstruction" yaml:"inlineCustomInstruction"`
}

