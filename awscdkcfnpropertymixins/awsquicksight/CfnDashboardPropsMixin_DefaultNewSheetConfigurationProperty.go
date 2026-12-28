package awsquicksight


// The configuration for default new sheet settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultNewSheetConfigurationProperty: quicksight.CfnDashboardPropsMixin.DefaultNewSheetConfigurationProperty = {
//     interactiveLayoutConfiguration: {
//       freeForm: {
//         canvasSizeOptions: {
//           screenCanvasSizeOptions: {
//             optimizedViewPortWidth: 'optimizedViewPortWidth',
//           },
//         },
//       },
//       grid: {
//         canvasSizeOptions: {
//           screenCanvasSizeOptions: {
//             optimizedViewPortWidth: 'optimizedViewPortWidth',
//             resizeOption: 'resizeOption',
//           },
//         },
//       },
//     },
//     paginatedLayoutConfiguration: {
//       sectionBased: {
//         canvasSizeOptions: {
//           paperCanvasSizeOptions: {
//             paperMargin: {
//               bottom: 'bottom',
//               left: 'left',
//               right: 'right',
//               top: 'top',
//             },
//             paperOrientation: 'paperOrientation',
//             paperSize: 'paperSize',
//           },
//         },
//       },
//     },
//     sheetContentType: 'sheetContentType',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultnewsheetconfiguration.html
//
type CfnDashboardPropsMixin_DefaultNewSheetConfigurationProperty struct {
	// The options that determine the default settings for interactive layout configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultnewsheetconfiguration.html#cfn-quicksight-dashboard-defaultnewsheetconfiguration-interactivelayoutconfiguration
	//
	InteractiveLayoutConfiguration interface{} `field:"optional" json:"interactiveLayoutConfiguration" yaml:"interactiveLayoutConfiguration"`
	// The options that determine the default settings for a paginated layout configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultnewsheetconfiguration.html#cfn-quicksight-dashboard-defaultnewsheetconfiguration-paginatedlayoutconfiguration
	//
	PaginatedLayoutConfiguration interface{} `field:"optional" json:"paginatedLayoutConfiguration" yaml:"paginatedLayoutConfiguration"`
	// The option that determines the sheet content type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-defaultnewsheetconfiguration.html#cfn-quicksight-dashboard-defaultnewsheetconfiguration-sheetcontenttype
	//
	SheetContentType *string `field:"optional" json:"sheetContentType" yaml:"sheetContentType"`
}

