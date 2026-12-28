package awsquicksight


// The option that determines the text display size.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const fontSizeProperty: quicksight.CfnDashboardPropsMixin.FontSizeProperty = {
//     absolute: 'absolute',
//     relative: 'relative',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fontsize.html
//
type CfnDashboardPropsMixin_FontSizeProperty struct {
	// The font size that you want to use in px.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fontsize.html#cfn-quicksight-dashboard-fontsize-absolute
	//
	Absolute *string `field:"optional" json:"absolute" yaml:"absolute"`
	// The lexical name for the text size, proportional to its surrounding context.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-fontsize.html#cfn-quicksight-dashboard-fontsize-relative
	//
	Relative *string `field:"optional" json:"relative" yaml:"relative"`
}

