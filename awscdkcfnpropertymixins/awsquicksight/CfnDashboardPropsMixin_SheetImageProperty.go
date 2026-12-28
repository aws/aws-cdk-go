package awsquicksight


// An image that is located on a sheet.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetImageProperty: quicksight.CfnDashboardPropsMixin.SheetImageProperty = {
//     actions: [{
//       actionOperations: [{
//         navigationOperation: {
//           localNavigationConfiguration: {
//             targetSheetId: 'targetSheetId',
//           },
//         },
//         setParametersOperation: {
//           parameterValueConfigurations: [{
//             destinationParameterName: 'destinationParameterName',
//             value: {
//               customValuesConfiguration: {
//                 customValues: {
//                   dateTimeValues: ['dateTimeValues'],
//                   decimalValues: [123],
//                   integerValues: [123],
//                   stringValues: ['stringValues'],
//                 },
//                 includeNullValue: false,
//               },
//               selectAllValueOptions: 'selectAllValueOptions',
//               sourceColumn: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//               sourceField: 'sourceField',
//               sourceParameterName: 'sourceParameterName',
//             },
//           }],
//         },
//         urlOperation: {
//           urlTarget: 'urlTarget',
//           urlTemplate: 'urlTemplate',
//         },
//       }],
//       customActionId: 'customActionId',
//       name: 'name',
//       status: 'status',
//       trigger: 'trigger',
//     }],
//     imageContentAltText: 'imageContentAltText',
//     interactions: {
//       imageMenuOption: {
//         availabilityStatus: 'availabilityStatus',
//       },
//     },
//     scaling: {
//       scalingType: 'scalingType',
//     },
//     sheetImageId: 'sheetImageId',
//     source: {
//       sheetImageStaticFileSource: {
//         staticFileId: 'staticFileId',
//       },
//     },
//     tooltip: {
//       tooltipText: {
//         plainText: 'plainText',
//       },
//       visibility: 'visibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html
//
type CfnDashboardPropsMixin_SheetImageProperty struct {
	// A list of custom actions that are configured for an image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The alt text for the image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-imagecontentalttext
	//
	ImageContentAltText *string `field:"optional" json:"imageContentAltText" yaml:"imageContentAltText"`
	// The general image interactions setup for an image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-interactions
	//
	Interactions interface{} `field:"optional" json:"interactions" yaml:"interactions"`
	// Determines how the image is scaled.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-scaling
	//
	Scaling interface{} `field:"optional" json:"scaling" yaml:"scaling"`
	// The ID of the sheet image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-sheetimageid
	//
	SheetImageId *string `field:"optional" json:"sheetImageId" yaml:"sheetImageId"`
	// The source of the image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// The tooltip to be shown when hovering over the image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sheetimage.html#cfn-quicksight-dashboard-sheetimage-tooltip
	//
	Tooltip interface{} `field:"optional" json:"tooltip" yaml:"tooltip"`
}

