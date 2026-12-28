package awsquicksight


// The declaration definition of a parameter.
//
// For more information, see [Parameters in Amazon Quick Sight](https://docs.aws.amazon.com/quicksight/latest/user/parameters-in-quicksight.html) in the *Amazon Quick Suite User Guide* .
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const parameterDeclarationProperty: quicksight.CfnDashboardPropsMixin.ParameterDeclarationProperty = {
//     dateTimeParameterDeclaration: {
//       defaultValues: {
//         dynamicValue: {
//           defaultValueColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           groupNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           userNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         rollingDate: {
//           dataSetIdentifier: 'dataSetIdentifier',
//           expression: 'expression',
//         },
//         staticValues: ['staticValues'],
//       },
//       mappedDataSetParameters: [{
//         dataSetIdentifier: 'dataSetIdentifier',
//         dataSetParameterName: 'dataSetParameterName',
//       }],
//       name: 'name',
//       timeGranularity: 'timeGranularity',
//       valueWhenUnset: {
//         customValue: 'customValue',
//         valueWhenUnsetOption: 'valueWhenUnsetOption',
//       },
//     },
//     decimalParameterDeclaration: {
//       defaultValues: {
//         dynamicValue: {
//           defaultValueColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           groupNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           userNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         staticValues: [123],
//       },
//       mappedDataSetParameters: [{
//         dataSetIdentifier: 'dataSetIdentifier',
//         dataSetParameterName: 'dataSetParameterName',
//       }],
//       name: 'name',
//       parameterValueType: 'parameterValueType',
//       valueWhenUnset: {
//         customValue: 123,
//         valueWhenUnsetOption: 'valueWhenUnsetOption',
//       },
//     },
//     integerParameterDeclaration: {
//       defaultValues: {
//         dynamicValue: {
//           defaultValueColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           groupNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           userNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         staticValues: [123],
//       },
//       mappedDataSetParameters: [{
//         dataSetIdentifier: 'dataSetIdentifier',
//         dataSetParameterName: 'dataSetParameterName',
//       }],
//       name: 'name',
//       parameterValueType: 'parameterValueType',
//       valueWhenUnset: {
//         customValue: 123,
//         valueWhenUnsetOption: 'valueWhenUnsetOption',
//       },
//     },
//     stringParameterDeclaration: {
//       defaultValues: {
//         dynamicValue: {
//           defaultValueColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           groupNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           userNameColumn: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         staticValues: ['staticValues'],
//       },
//       mappedDataSetParameters: [{
//         dataSetIdentifier: 'dataSetIdentifier',
//         dataSetParameterName: 'dataSetParameterName',
//       }],
//       name: 'name',
//       parameterValueType: 'parameterValueType',
//       valueWhenUnset: {
//         customValue: 'customValue',
//         valueWhenUnsetOption: 'valueWhenUnsetOption',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parameterdeclaration.html
//
type CfnDashboardPropsMixin_ParameterDeclarationProperty struct {
	// A parameter declaration for the `DateTime` data type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parameterdeclaration.html#cfn-quicksight-dashboard-parameterdeclaration-datetimeparameterdeclaration
	//
	DateTimeParameterDeclaration interface{} `field:"optional" json:"dateTimeParameterDeclaration" yaml:"dateTimeParameterDeclaration"`
	// A parameter declaration for the `Decimal` data type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parameterdeclaration.html#cfn-quicksight-dashboard-parameterdeclaration-decimalparameterdeclaration
	//
	DecimalParameterDeclaration interface{} `field:"optional" json:"decimalParameterDeclaration" yaml:"decimalParameterDeclaration"`
	// A parameter declaration for the `Integer` data type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parameterdeclaration.html#cfn-quicksight-dashboard-parameterdeclaration-integerparameterdeclaration
	//
	IntegerParameterDeclaration interface{} `field:"optional" json:"integerParameterDeclaration" yaml:"integerParameterDeclaration"`
	// A parameter declaration for the `String` data type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-parameterdeclaration.html#cfn-quicksight-dashboard-parameterdeclaration-stringparameterdeclaration
	//
	StringParameterDeclaration interface{} `field:"optional" json:"stringParameterDeclaration" yaml:"stringParameterDeclaration"`
}

