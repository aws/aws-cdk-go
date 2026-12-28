package awsquicksight


// A grid layout to define the placement of sheet control.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetControlLayoutProperty: quicksight.CfnDashboardPropsMixin.SheetControlLayoutProperty = {
//     configuration: {
//       gridLayout: {
//         canvasSizeOptions: {
//           screenCanvasSizeOptions: {
//             optimizedViewPortWidth: 'optimizedViewPortWidth',
//             resizeOption: 'resizeOption',
//           },
//         },
//         elements: [{
//           backgroundStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           borderRadius: 'borderRadius',
//           borderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//           columnIndex: 123,
//           columnSpan: 123,
//           elementId: 'elementId',
//           elementType: 'elementType',
//           loadingAnimation: {
//             visibility: 'visibility',
//           },
//           padding: 'padding',
//           rowIndex: 123,
//           rowSpan: 123,
//           selectedBorderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//         }],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrollayout.html
//
type CfnDashboardPropsMixin_SheetControlLayoutProperty struct {
	// The configuration that determines the elements and canvas size options of sheet control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrollayout.html#cfn-quicksight-dashboard-sheetcontrollayout-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
}

