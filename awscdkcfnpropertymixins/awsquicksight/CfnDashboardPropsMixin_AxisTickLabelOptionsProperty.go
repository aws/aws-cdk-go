package awsquicksight


// The tick label options of an axis.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const axisTickLabelOptionsProperty: quicksight.CfnDashboardPropsMixin.AxisTickLabelOptionsProperty = {
//     labelOptions: {
//       customLabel: 'customLabel',
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       visibility: 'visibility',
//     },
//     rotationAngle: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisticklabeloptions.html
//
type CfnDashboardPropsMixin_AxisTickLabelOptionsProperty struct {
	// Determines whether or not the axis ticks are visible.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisticklabeloptions.html#cfn-quicksight-dashboard-axisticklabeloptions-labeloptions
	//
	LabelOptions interface{} `field:"optional" json:"labelOptions" yaml:"labelOptions"`
	// The rotation angle of the axis tick labels.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-axisticklabeloptions.html#cfn-quicksight-dashboard-axisticklabeloptions-rotationangle
	//
	RotationAngle *float64 `field:"optional" json:"rotationAngle" yaml:"rotationAngle"`
}

