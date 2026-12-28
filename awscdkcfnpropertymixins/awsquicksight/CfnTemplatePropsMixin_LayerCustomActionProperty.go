package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const layerCustomActionProperty: quicksight.CfnTemplatePropsMixin.LayerCustomActionProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html
//
type CfnTemplatePropsMixin_LayerCustomActionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html#cfn-quicksight-template-layercustomaction-actionoperations
	//
	ActionOperations interface{} `field:"optional" json:"actionOperations" yaml:"actionOperations"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html#cfn-quicksight-template-layercustomaction-customactionid
	//
	CustomActionId *string `field:"optional" json:"customActionId" yaml:"customActionId"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html#cfn-quicksight-template-layercustomaction-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html#cfn-quicksight-template-layercustomaction-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layercustomaction.html#cfn-quicksight-template-layercustomaction-trigger
	//
	Trigger *string `field:"optional" json:"trigger" yaml:"trigger"`
}

