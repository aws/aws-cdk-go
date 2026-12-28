package awsquicksight


// The set parameter operation that sets parameters in custom action.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const customActionSetParametersOperationProperty: quicksight.CfnDashboardPropsMixin.CustomActionSetParametersOperationProperty = {
//     parameterValueConfigurations: [{
//       destinationParameterName: 'destinationParameterName',
//       value: {
//         customValuesConfiguration: {
//           customValues: {
//             dateTimeValues: ['dateTimeValues'],
//             decimalValues: [123],
//             integerValues: [123],
//             stringValues: ['stringValues'],
//           },
//           includeNullValue: false,
//         },
//         selectAllValueOptions: 'selectAllValueOptions',
//         sourceColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         sourceField: 'sourceField',
//         sourceParameterName: 'sourceParameterName',
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customactionsetparametersoperation.html
//
type CfnDashboardPropsMixin_CustomActionSetParametersOperationProperty struct {
	// The parameter that determines the value configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-customactionsetparametersoperation.html#cfn-quicksight-dashboard-customactionsetparametersoperation-parametervalueconfigurations
	//
	ParameterValueConfigurations interface{} `field:"optional" json:"parameterValueConfigurations" yaml:"parameterValueConfigurations"`
}

