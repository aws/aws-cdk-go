package awsquicksight


// A parameter declaration for the `DateTime` data type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dateTimeParameterDeclarationProperty: quicksight.CfnDashboardPropsMixin.DateTimeParameterDeclarationProperty = {
//     defaultValues: {
//       dynamicValue: {
//         defaultValueColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         groupNameColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         userNameColumn: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//       },
//       rollingDate: {
//         dataSetIdentifier: 'dataSetIdentifier',
//         expression: 'expression',
//       },
//       staticValues: ['staticValues'],
//     },
//     mappedDataSetParameters: [{
//       dataSetIdentifier: 'dataSetIdentifier',
//       dataSetParameterName: 'dataSetParameterName',
//     }],
//     name: 'name',
//     timeGranularity: 'timeGranularity',
//     valueWhenUnset: {
//       customValue: 'customValue',
//       valueWhenUnsetOption: 'valueWhenUnsetOption',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html
//
type CfnDashboardPropsMixin_DateTimeParameterDeclarationProperty struct {
	// The default values of a parameter.
	//
	// If the parameter is a single-value parameter, a maximum of one default value can be provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html#cfn-quicksight-dashboard-datetimeparameterdeclaration-defaultvalues
	//
	DefaultValues interface{} `field:"optional" json:"defaultValues" yaml:"defaultValues"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html#cfn-quicksight-dashboard-datetimeparameterdeclaration-mappeddatasetparameters
	//
	MappedDataSetParameters interface{} `field:"optional" json:"mappedDataSetParameters" yaml:"mappedDataSetParameters"`
	// The name of the parameter that is being declared.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html#cfn-quicksight-dashboard-datetimeparameterdeclaration-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The level of time precision that is used to aggregate `DateTime` values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html#cfn-quicksight-dashboard-datetimeparameterdeclaration-timegranularity
	//
	TimeGranularity *string `field:"optional" json:"timeGranularity" yaml:"timeGranularity"`
	// The configuration that defines the default value of a `DateTime` parameter when a value has not been set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-datetimeparameterdeclaration.html#cfn-quicksight-dashboard-datetimeparameterdeclaration-valuewhenunset
	//
	ValueWhenUnset interface{} `field:"optional" json:"valueWhenUnset" yaml:"valueWhenUnset"`
}

