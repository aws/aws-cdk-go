package awsquicksight


// A structure that represents the cell value synonym.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const cellValueSynonymProperty: quicksight.CfnTopicPropsMixin.CellValueSynonymProperty = {
//     cellValue: 'cellValue',
//     synonyms: ['synonyms'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-cellvaluesynonym.html
//
type CfnTopicPropsMixin_CellValueSynonymProperty struct {
	// The cell value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-cellvaluesynonym.html#cfn-quicksight-topic-cellvaluesynonym-cellvalue
	//
	CellValue *string `field:"optional" json:"cellValue" yaml:"cellValue"`
	// Other names or aliases for the cell value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-cellvaluesynonym.html#cfn-quicksight-topic-cellvaluesynonym-synonyms
	//
	Synonyms *[]*string `field:"optional" json:"synonyms" yaml:"synonyms"`
}

