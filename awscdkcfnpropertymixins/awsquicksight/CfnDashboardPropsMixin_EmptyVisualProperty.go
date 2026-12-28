package awsquicksight


// An empty visual.
//
// Empty visuals are used in layouts but have not been configured to show any data. A new visual created in the Quick Sight console is considered an `EmptyVisual` until a visual type is selected.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const emptyVisualProperty: quicksight.CfnDashboardPropsMixin.EmptyVisualProperty = {
//     actions: [{
//       actionOperations: [{
//         filterOperation: {
//           selectedFieldsConfiguration: {
//             selectedColumns: [{
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             }],
//             selectedFieldOptions: 'selectedFieldOptions',
//             selectedFields: ['selectedFields'],
//           },
//           targetVisualsConfiguration: {
//             sameSheetTargetVisualConfiguration: {
//               targetVisualOptions: 'targetVisualOptions',
//               targetVisuals: ['targetVisuals'],
//             },
//           },
//         },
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
//     dataSetIdentifier: 'dataSetIdentifier',
//     topicIdentifier: 'topicIdentifier',
//     visualId: 'visualId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-emptyvisual.html
//
type CfnDashboardPropsMixin_EmptyVisualProperty struct {
	// The list of custom actions that are configured for a visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-emptyvisual.html#cfn-quicksight-dashboard-emptyvisual-actions
	//
	Actions interface{} `field:"optional" json:"actions" yaml:"actions"`
	// The data set that is used in the empty visual.
	//
	// Every visual requires a dataset to render.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-emptyvisual.html#cfn-quicksight-dashboard-emptyvisual-datasetidentifier
	//
	// Default: - "".
	//
	DataSetIdentifier *string `field:"optional" json:"dataSetIdentifier" yaml:"dataSetIdentifier"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-emptyvisual.html#cfn-quicksight-dashboard-emptyvisual-topicidentifier
	//
	TopicIdentifier *string `field:"optional" json:"topicIdentifier" yaml:"topicIdentifier"`
	// The unique identifier of a visual.
	//
	// This identifier must be unique within the context of a dashboard, template, or analysis. Two dashboards, analyses, or templates can have visuals with the same identifiers.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-emptyvisual.html#cfn-quicksight-dashboard-emptyvisual-visualid
	//
	VisualId *string `field:"optional" json:"visualId" yaml:"visualId"`
}

