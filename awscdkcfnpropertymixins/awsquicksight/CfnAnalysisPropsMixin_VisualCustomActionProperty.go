package awsquicksight


// A custom action defined on a visual.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const visualCustomActionProperty: quicksight.CfnAnalysisPropsMixin.VisualCustomActionProperty = {
//     actionOperations: [{
//       filterOperation: {
//         selectedFieldsConfiguration: {
//           selectedColumns: [{
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           }],
//           selectedFieldOptions: 'selectedFieldOptions',
//           selectedFields: ['selectedFields'],
//         },
//         targetVisualsConfiguration: {
//           sameSheetTargetVisualConfiguration: {
//             targetVisualOptions: 'targetVisualOptions',
//             targetVisuals: ['targetVisuals'],
//           },
//         },
//       },
//       navigationOperation: {
//         localNavigationConfiguration: {
//           targetSheetId: 'targetSheetId',
//         },
//       },
//       setParametersOperation: {
//         parameterValueConfigurations: [{
//           destinationParameterName: 'destinationParameterName',
//           value: {
//             customValuesConfiguration: {
//               customValues: {
//                 dateTimeValues: ['dateTimeValues'],
//                 decimalValues: [123],
//                 integerValues: [123],
//                 stringValues: ['stringValues'],
//               },
//               includeNullValue: false,
//             },
//             selectAllValueOptions: 'selectAllValueOptions',
//             sourceColumn: {
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             },
//             sourceField: 'sourceField',
//             sourceParameterName: 'sourceParameterName',
//           },
//         }],
//       },
//       urlOperation: {
//         urlTarget: 'urlTarget',
//         urlTemplate: 'urlTemplate',
//       },
//     }],
//     customActionId: 'customActionId',
//     name: 'name',
//     status: 'status',
//     trigger: 'trigger',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html
//
type CfnAnalysisPropsMixin_VisualCustomActionProperty struct {
	// A list of `VisualCustomActionOperations` .
	//
	// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html#cfn-quicksight-analysis-visualcustomaction-actionoperations
	//
	ActionOperations interface{} `field:"optional" json:"actionOperations" yaml:"actionOperations"`
	// The ID of the `VisualCustomAction` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html#cfn-quicksight-analysis-visualcustomaction-customactionid
	//
	CustomActionId *string `field:"optional" json:"customActionId" yaml:"customActionId"`
	// The name of the `VisualCustomAction` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html#cfn-quicksight-analysis-visualcustomaction-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The status of the `VisualCustomAction` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html#cfn-quicksight-analysis-visualcustomaction-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// The trigger of the `VisualCustomAction` .
	//
	// Valid values are defined as follows:
	//
	// - `DATA_POINT_CLICK` : Initiates a custom action by a left pointer click on a data point.
	// - `DATA_POINT_MENU` : Initiates a custom action by right pointer click from the menu.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-visualcustomaction.html#cfn-quicksight-analysis-visualcustomaction-trigger
	//
	Trigger *string `field:"optional" json:"trigger" yaml:"trigger"`
}

