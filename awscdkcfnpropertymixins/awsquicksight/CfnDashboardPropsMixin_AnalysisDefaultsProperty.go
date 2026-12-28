package awsquicksight


// The configuration for default analysis settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const analysisDefaultsProperty: quicksight.CfnDashboardPropsMixin.AnalysisDefaultsProperty = {
//     defaultNewSheetConfiguration: {
//       interactiveLayoutConfiguration: {
//         freeForm: {
//           canvasSizeOptions: {
//             screenCanvasSizeOptions: {
//               optimizedViewPortWidth: 'optimizedViewPortWidth',
//             },
//           },
//         },
//         grid: {
//           canvasSizeOptions: {
//             screenCanvasSizeOptions: {
//               optimizedViewPortWidth: 'optimizedViewPortWidth',
//               resizeOption: 'resizeOption',
//             },
//           },
//         },
//       },
//       paginatedLayoutConfiguration: {
//         sectionBased: {
//           canvasSizeOptions: {
//             paperCanvasSizeOptions: {
//               paperMargin: {
//                 bottom: 'bottom',
//                 left: 'left',
//                 right: 'right',
//                 top: 'top',
//               },
//               paperOrientation: 'paperOrientation',
//               paperSize: 'paperSize',
//             },
//           },
//         },
//       },
//       sheetContentType: 'sheetContentType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-analysisdefaults.html
//
type CfnDashboardPropsMixin_AnalysisDefaultsProperty struct {
	// The configuration for default new sheet settings.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-analysisdefaults.html#cfn-quicksight-dashboard-analysisdefaults-defaultnewsheetconfiguration
	//
	DefaultNewSheetConfiguration interface{} `field:"optional" json:"defaultNewSheetConfiguration" yaml:"defaultNewSheetConfiguration"`
}

