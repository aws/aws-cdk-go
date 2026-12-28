package awsquicksight


// Sheet controls option.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetControlsOptionProperty: quicksight.CfnDashboardPropsMixin.SheetControlsOptionProperty = {
//     visibilityState: 'visibilityState',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrolsoption.html
//
type CfnDashboardPropsMixin_SheetControlsOptionProperty struct {
	// Visibility state.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrolsoption.html#cfn-quicksight-dashboard-sheetcontrolsoption-visibilitystate
	//
	VisibilityState *string `field:"optional" json:"visibilityState" yaml:"visibilityState"`
}

