package awsquicksight


// The total options for a table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const totalOptionsProperty: quicksight.CfnDashboardPropsMixin.TotalOptionsProperty = {
//     customLabel: 'customLabel',
//     placement: 'placement',
//     scrollStatus: 'scrollStatus',
//     totalAggregationOptions: [{
//       fieldId: 'fieldId',
//       totalAggregationFunction: {
//         simpleTotalAggregationFunction: 'simpleTotalAggregationFunction',
//       },
//     }],
//     totalCellStyle: {
//       backgroundColor: 'backgroundColor',
//       border: {
//         sideSpecificBorder: {
//           bottom: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerHorizontal: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           innerVertical: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           left: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           right: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//           top: {
//             color: 'color',
//             style: 'style',
//             thickness: 123,
//           },
//         },
//         uniformBorder: {
//           color: 'color',
//           style: 'style',
//           thickness: 123,
//         },
//       },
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
//       height: 123,
//       horizontalTextAlignment: 'horizontalTextAlignment',
//       textWrap: 'textWrap',
//       verticalTextAlignment: 'verticalTextAlignment',
//       visibility: 'visibility',
//     },
//     totalsVisibility: 'totalsVisibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html
//
type CfnDashboardPropsMixin_TotalOptionsProperty struct {
	// The custom label string for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-customlabel
	//
	CustomLabel *string `field:"optional" json:"customLabel" yaml:"customLabel"`
	// The placement (start, end) for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-placement
	//
	Placement *string `field:"optional" json:"placement" yaml:"placement"`
	// The scroll status (pinned, scrolled) for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-scrollstatus
	//
	ScrollStatus *string `field:"optional" json:"scrollStatus" yaml:"scrollStatus"`
	// The total aggregation settings for each value field.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-totalaggregationoptions
	//
	TotalAggregationOptions interface{} `field:"optional" json:"totalAggregationOptions" yaml:"totalAggregationOptions"`
	// Cell styling options for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-totalcellstyle
	//
	TotalCellStyle interface{} `field:"optional" json:"totalCellStyle" yaml:"totalCellStyle"`
	// The visibility configuration for the total cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-totaloptions.html#cfn-quicksight-dashboard-totaloptions-totalsvisibility
	//
	TotalsVisibility *string `field:"optional" json:"totalsVisibility" yaml:"totalsVisibility"`
}

