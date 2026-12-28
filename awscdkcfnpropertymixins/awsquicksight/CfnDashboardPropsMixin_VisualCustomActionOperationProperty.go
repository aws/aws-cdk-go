package awsquicksight


// The operation that is defined by the custom action.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualCustomActionOperationProperty: quicksight.CfnDashboardPropsMixin.VisualCustomActionOperationProperty = {
//     filterOperation: {
//       selectedFieldsConfiguration: {
//         selectedColumns: [{
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         }],
//         selectedFieldOptions: 'selectedFieldOptions',
//         selectedFields: ['selectedFields'],
//       },
//       targetVisualsConfiguration: {
//         sameSheetTargetVisualConfiguration: {
//           targetVisualOptions: 'targetVisualOptions',
//           targetVisuals: ['targetVisuals'],
//         },
//       },
//     },
//     navigationOperation: {
//       localNavigationConfiguration: {
//         targetSheetId: 'targetSheetId',
//       },
//     },
//     setParametersOperation: {
//       parameterValueConfigurations: [{
//         destinationParameterName: 'destinationParameterName',
//         value: {
//           customValuesConfiguration: {
//             customValues: {
//               dateTimeValues: ['dateTimeValues'],
//               decimalValues: [123],
//               integerValues: [123],
//               stringValues: ['stringValues'],
//             },
//             includeNullValue: false,
//           },
//           selectAllValueOptions: 'selectAllValueOptions',
//           sourceColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           sourceField: 'sourceField',
//           sourceParameterName: 'sourceParameterName',
//         },
//       }],
//     },
//     urlOperation: {
//       urlTarget: 'urlTarget',
//       urlTemplate: 'urlTemplate',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualcustomactionoperation.html
//
type CfnDashboardPropsMixin_VisualCustomActionOperationProperty struct {
	// The filter operation that filters data included in a visual or in an entire sheet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualcustomactionoperation.html#cfn-quicksight-dashboard-visualcustomactionoperation-filteroperation
	//
	FilterOperation interface{} `field:"optional" json:"filterOperation" yaml:"filterOperation"`
	// The navigation operation that navigates between different sheets in the same analysis.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualcustomactionoperation.html#cfn-quicksight-dashboard-visualcustomactionoperation-navigationoperation
	//
	NavigationOperation interface{} `field:"optional" json:"navigationOperation" yaml:"navigationOperation"`
	// The set parameter operation that sets parameters in custom action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualcustomactionoperation.html#cfn-quicksight-dashboard-visualcustomactionoperation-setparametersoperation
	//
	SetParametersOperation interface{} `field:"optional" json:"setParametersOperation" yaml:"setParametersOperation"`
	// The URL operation that opens a link to another webpage.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-visualcustomactionoperation.html#cfn-quicksight-dashboard-visualcustomactionoperation-urloperation
	//
	UrlOperation interface{} `field:"optional" json:"urlOperation" yaml:"urlOperation"`
}

