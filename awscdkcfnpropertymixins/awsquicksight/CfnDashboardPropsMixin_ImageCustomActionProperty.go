package awsquicksight


// A custom action defined on an image.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const imageCustomActionProperty: quicksight.CfnDashboardPropsMixin.ImageCustomActionProperty = {
//     actionOperations: [{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html
//
type CfnDashboardPropsMixin_ImageCustomActionProperty struct {
	// A list of `ImageCustomActionOperations` .
	//
	// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html#cfn-quicksight-dashboard-imagecustomaction-actionoperations
	//
	ActionOperations interface{} `field:"optional" json:"actionOperations" yaml:"actionOperations"`
	// The ID of the custom action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html#cfn-quicksight-dashboard-imagecustomaction-customactionid
	//
	CustomActionId *string `field:"optional" json:"customActionId" yaml:"customActionId"`
	// The name of the custom action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html#cfn-quicksight-dashboard-imagecustomaction-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The status of the custom action.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html#cfn-quicksight-dashboard-imagecustomaction-status
	//
	Status *string `field:"optional" json:"status" yaml:"status"`
	// The trigger of the `VisualCustomAction` .
	//
	// Valid values are defined as follows:
	//
	// - `CLICK` : Initiates a custom action by a left pointer click on a data point.
	// - `MENU` : Initiates a custom action by right pointer click from the menu.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-imagecustomaction.html#cfn-quicksight-dashboard-imagecustomaction-trigger
	//
	Trigger *string `field:"optional" json:"trigger" yaml:"trigger"`
}

