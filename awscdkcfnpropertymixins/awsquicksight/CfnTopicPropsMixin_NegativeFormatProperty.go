package awsquicksight


// A structure that represents a negative format.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const negativeFormatProperty: quicksight.CfnTopicPropsMixin.NegativeFormatProperty = {
//     prefix: 'prefix',
//     suffix: 'suffix',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-negativeformat.html
//
type CfnTopicPropsMixin_NegativeFormatProperty struct {
	// The prefix for a negative format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-negativeformat.html#cfn-quicksight-topic-negativeformat-prefix
	//
	Prefix *string `field:"optional" json:"prefix" yaml:"prefix"`
	// The suffix for a negative format.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-negativeformat.html#cfn-quicksight-topic-negativeformat-suffix
	//
	Suffix *string `field:"optional" json:"suffix" yaml:"suffix"`
}

