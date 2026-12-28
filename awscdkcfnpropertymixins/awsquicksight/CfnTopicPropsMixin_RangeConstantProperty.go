package awsquicksight


// The value of the constant that is used to specify the endpoints of a range filter.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const rangeConstantProperty: quicksight.CfnTopicPropsMixin.RangeConstantProperty = {
//     maximum: 'maximum',
//     minimum: 'minimum',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-rangeconstant.html
//
type CfnTopicPropsMixin_RangeConstantProperty struct {
	// The maximum value for a range constant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-rangeconstant.html#cfn-quicksight-topic-rangeconstant-maximum
	//
	Maximum *string `field:"optional" json:"maximum" yaml:"maximum"`
	// The minimum value for a range constant.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-topic-rangeconstant.html#cfn-quicksight-topic-rangeconstant-minimum
	//
	Minimum *string `field:"optional" json:"minimum" yaml:"minimum"`
}

