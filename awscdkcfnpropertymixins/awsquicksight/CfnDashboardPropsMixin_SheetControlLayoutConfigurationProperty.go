package awsquicksight


// The configuration that determines the elements and canvas size options of sheet control.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetControlLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.SheetControlLayoutConfigurationProperty = {
//     gridLayout: {
//       canvasSizeOptions: {
//         screenCanvasSizeOptions: {
//           optimizedViewPortWidth: 'optimizedViewPortWidth',
//           resizeOption: 'resizeOption',
//         },
//       },
//       elements: [{
//         backgroundStyle: {
//           color: 'color',
//           visibility: 'visibility',
//         },
//         borderRadius: 'borderRadius',
//         borderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//           width: 'width',
//         },
//         columnIndex: 123,
//         columnSpan: 123,
//         elementId: 'elementId',
//         elementType: 'elementType',
//         loadingAnimation: {
//           visibility: 'visibility',
//         },
//         padding: 'padding',
//         rowIndex: 123,
//         rowSpan: 123,
//         selectedBorderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//           width: 'width',
//         },
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrollayoutconfiguration.html
//
type CfnDashboardPropsMixin_SheetControlLayoutConfigurationProperty struct {
	// The configuration that determines the elements and canvas size options of sheet control.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetcontrollayoutconfiguration.html#cfn-quicksight-dashboard-sheetcontrollayoutconfiguration-gridlayout
	//
	GridLayout interface{} `field:"optional" json:"gridLayout" yaml:"gridLayout"`
}

