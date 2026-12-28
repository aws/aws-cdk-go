package awsquicksight


// The range options for the data zoom scroll bar.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visibleRangeOptionsProperty: quicksight.CfnTemplatePropsMixin.VisibleRangeOptionsProperty = {
//     percentRange: {
//       from: 123,
//       to: 123,
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-visiblerangeoptions.html
//
type CfnTemplatePropsMixin_VisibleRangeOptionsProperty struct {
	// The percent range in the visible range.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-visiblerangeoptions.html#cfn-quicksight-template-visiblerangeoptions-percentrange
	//
	PercentRange interface{} `field:"optional" json:"percentRange" yaml:"percentRange"`
}

