package awsquicksight


// A structure that represents a default formatting definition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultFormattingProperty: quicksight.CfnTopicPropsMixin.DefaultFormattingProperty = {
//     displayFormat: 'displayFormat',
//     displayFormatOptions: {
//       blankCellFormat: 'blankCellFormat',
//       currencySymbol: 'currencySymbol',
//       dateFormat: 'dateFormat',
//       decimalSeparator: 'decimalSeparator',
//       fractionDigits: 123,
//       groupingSeparator: 'groupingSeparator',
//       negativeFormat: {
//         prefix: 'prefix',
//         suffix: 'suffix',
//       },
//       prefix: 'prefix',
//       suffix: 'suffix',
//       unitScaler: 'unitScaler',
//       useBlankCellFormat: false,
//       useGrouping: false,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-defaultformatting.html
//
type CfnTopicPropsMixin_DefaultFormattingProperty struct {
	// The display format.
	//
	// Valid values for this structure are `AUTO` , `PERCENT` , `CURRENCY` , `NUMBER` , `DATE` , and `STRING` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-defaultformatting.html#cfn-quicksight-topic-defaultformatting-displayformat
	//
	DisplayFormat *string `field:"optional" json:"displayFormat" yaml:"displayFormat"`
	// The additional options for display formatting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-defaultformatting.html#cfn-quicksight-topic-defaultformatting-displayformatoptions
	//
	DisplayFormatOptions interface{} `field:"optional" json:"displayFormatOptions" yaml:"displayFormatOptions"`
}

