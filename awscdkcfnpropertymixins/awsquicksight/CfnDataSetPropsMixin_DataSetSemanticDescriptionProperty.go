package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetSemanticDescriptionProperty: quicksight.CfnDataSetPropsMixin.DataSetSemanticDescriptionProperty = {
//     text: 'text',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetsemanticdescription.html
//
type CfnDataSetPropsMixin_DataSetSemanticDescriptionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetsemanticdescription.html#cfn-quicksight-dataset-datasetsemanticdescription-text
	//
	Text *string `field:"optional" json:"text" yaml:"text"`
}

