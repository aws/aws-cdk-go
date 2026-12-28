package awsquicksight


// The label options for an axis on a chart.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const chartAxisLabelOptionsProperty: quicksight.CfnDashboardPropsMixin.ChartAxisLabelOptionsProperty = {
//     axisLabelOptions: [{
//       applyTo: {
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         fieldId: 'fieldId',
//       },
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
//     }],
//     sortIconVisibility: 'sortIconVisibility',
//     visibility: 'visibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-chartaxislabeloptions.html
//
type CfnDashboardPropsMixin_ChartAxisLabelOptionsProperty struct {
	// The label options for a chart axis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-chartaxislabeloptions.html#cfn-quicksight-dashboard-chartaxislabeloptions-axislabeloptions
	//
	AxisLabelOptions interface{} `field:"optional" json:"axisLabelOptions" yaml:"axisLabelOptions"`
	// The visibility configuration of the sort icon on a chart's axis label.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-chartaxislabeloptions.html#cfn-quicksight-dashboard-chartaxislabeloptions-sorticonvisibility
	//
	SortIconVisibility *string `field:"optional" json:"sortIconVisibility" yaml:"sortIconVisibility"`
	// The visibility of an axis label on a chart. Choose one of the following options:.
	//
	// - `VISIBLE` : Shows the axis.
	// - `HIDDEN` : Hides the axis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-chartaxislabeloptions.html#cfn-quicksight-dashboard-chartaxislabeloptions-visibility
	//
	Visibility *string `field:"optional" json:"visibility" yaml:"visibility"`
}

