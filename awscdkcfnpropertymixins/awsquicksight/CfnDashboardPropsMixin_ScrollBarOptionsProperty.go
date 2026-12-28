package awsquicksight


// The visual display options for a data zoom scroll bar.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const scrollBarOptionsProperty: quicksight.CfnDashboardPropsMixin.ScrollBarOptionsProperty = {
//     visibility: 'visibility',
//     visibleRange: {
//       percentRange: {
//         from: 123,
//         to: 123,
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-scrollbaroptions.html
//
type CfnDashboardPropsMixin_ScrollBarOptionsProperty struct {
	// The visibility of the data zoom scroll bar.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-scrollbaroptions.html#cfn-quicksight-dashboard-scrollbaroptions-visibility
	//
	Visibility *string `field:"optional" json:"visibility" yaml:"visibility"`
	// The visibility range for the data zoom scroll bar.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-scrollbaroptions.html#cfn-quicksight-dashboard-scrollbaroptions-visiblerange
	//
	VisibleRange interface{} `field:"optional" json:"visibleRange" yaml:"visibleRange"`
}

