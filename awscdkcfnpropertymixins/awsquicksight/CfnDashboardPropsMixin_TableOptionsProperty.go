package awsquicksight


// The table options for a table visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tableOptionsProperty: quicksight.CfnDashboardPropsMixin.TableOptionsProperty = {
//     cellStyle: {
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
//     headerStyle: {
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
//     orientation: 'orientation',
//     rowAlternateColorOptions: {
//       rowAlternateColors: ['rowAlternateColors'],
//       status: 'status',
//       usePrimaryBackgroundColor: 'usePrimaryBackgroundColor',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableoptions.html
//
type CfnDashboardPropsMixin_TableOptionsProperty struct {
	// The table cell style of table cells.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableoptions.html#cfn-quicksight-dashboard-tableoptions-cellstyle
	//
	CellStyle interface{} `field:"optional" json:"cellStyle" yaml:"cellStyle"`
	// The table cell style of a table header.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableoptions.html#cfn-quicksight-dashboard-tableoptions-headerstyle
	//
	HeaderStyle interface{} `field:"optional" json:"headerStyle" yaml:"headerStyle"`
	// The orientation (vertical, horizontal) for a table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableoptions.html#cfn-quicksight-dashboard-tableoptions-orientation
	//
	Orientation *string `field:"optional" json:"orientation" yaml:"orientation"`
	// The row alternate color options (widget status, row alternate colors) for a table.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tableoptions.html#cfn-quicksight-dashboard-tableoptions-rowalternatecoloroptions
	//
	RowAlternateColorOptions interface{} `field:"optional" json:"rowAlternateColorOptions" yaml:"rowAlternateColorOptions"`
}

