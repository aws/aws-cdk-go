package awsquicksight


// The display options for the visual tooltip.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tooltipOptionsProperty: quicksight.CfnDashboardPropsMixin.TooltipOptionsProperty = {
//     fieldBasedTooltip: {
//       aggregationVisibility: 'aggregationVisibility',
//       tooltipFields: [{
//         columnTooltipItem: {
//           aggregation: {
//             attributeAggregationFunction: {
//               simpleAttributeAggregation: 'simpleAttributeAggregation',
//               valueForMultipleValues: 'valueForMultipleValues',
//             },
//             categoricalAggregationFunction: 'categoricalAggregationFunction',
//             dateAggregationFunction: 'dateAggregationFunction',
//             numericalAggregationFunction: {
//               percentileAggregation: {
//                 percentileValue: 123,
//               },
//               simpleNumericalAggregation: 'simpleNumericalAggregation',
//             },
//           },
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           label: 'label',
//           tooltipTarget: 'tooltipTarget',
//           visibility: 'visibility',
//         },
//         fieldTooltipItem: {
//           fieldId: 'fieldId',
//           label: 'label',
//           tooltipTarget: 'tooltipTarget',
//           visibility: 'visibility',
//         },
//       }],
//       tooltipTitleType: 'tooltipTitleType',
//     },
//     selectedTooltipType: 'selectedTooltipType',
//     tooltipVisibility: 'tooltipVisibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html
//
type CfnDashboardPropsMixin_TooltipOptionsProperty struct {
	// The setup for the detailed tooltip.
	//
	// The tooltip setup is always saved. The display type is decided based on the tooltip type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-fieldbasedtooltip
	//
	FieldBasedTooltip interface{} `field:"optional" json:"fieldBasedTooltip" yaml:"fieldBasedTooltip"`
	// The selected type for the tooltip. Choose one of the following options:.
	//
	// - `BASIC` : A basic tooltip.
	// - `DETAILED` : A detailed tooltip.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-selectedtooltiptype
	//
	SelectedTooltipType *string `field:"optional" json:"selectedTooltipType" yaml:"selectedTooltipType"`
	// Determines whether or not the tooltip is visible.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipoptions.html#cfn-quicksight-dashboard-tooltipoptions-tooltipvisibility
	//
	TooltipVisibility *string `field:"optional" json:"tooltipVisibility" yaml:"tooltipVisibility"`
}

