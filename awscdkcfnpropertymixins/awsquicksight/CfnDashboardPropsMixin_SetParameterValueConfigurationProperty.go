package awsquicksight


// The configuration of adding parameters in action.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const setParameterValueConfigurationProperty: quicksight.CfnDashboardPropsMixin.SetParameterValueConfigurationProperty = {
//     destinationParameterName: 'destinationParameterName',
//     value: {
//       customValuesConfiguration: {
//         customValues: {
//           dateTimeValues: ['dateTimeValues'],
//           decimalValues: [123],
//           integerValues: [123],
//           stringValues: ['stringValues'],
//         },
//         includeNullValue: false,
//       },
//       selectAllValueOptions: 'selectAllValueOptions',
//       sourceColumn: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       sourceField: 'sourceField',
//       sourceParameterName: 'sourceParameterName',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-setparametervalueconfiguration.html
//
type CfnDashboardPropsMixin_SetParameterValueConfigurationProperty struct {
	// The destination parameter name of the `SetParameterValueConfiguration` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-setparametervalueconfiguration.html#cfn-quicksight-dashboard-setparametervalueconfiguration-destinationparametername
	//
	DestinationParameterName *string `field:"optional" json:"destinationParameterName" yaml:"destinationParameterName"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-setparametervalueconfiguration.html#cfn-quicksight-dashboard-setparametervalueconfiguration-value
	//
	Value interface{} `field:"optional" json:"value" yaml:"value"`
}

