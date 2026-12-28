package awsquicksight


// A parameter declaration for the `Integer` data type.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const integerParameterDeclarationProperty: quicksight.CfnTemplatePropsMixin.IntegerParameterDeclarationProperty = {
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
//       staticValues: [123],
//     },
//     mappedDataSetParameters: [{
//       dataSetIdentifier: 'dataSetIdentifier',
//       dataSetParameterName: 'dataSetParameterName',
//     }],
//     name: 'name',
//     parameterValueType: 'parameterValueType',
//     valueWhenUnset: {
//       customValue: 123,
//       valueWhenUnsetOption: 'valueWhenUnsetOption',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html
//
type CfnTemplatePropsMixin_IntegerParameterDeclarationProperty struct {
	// The default values of a parameter.
	//
	// If the parameter is a single-value parameter, a maximum of one default value can be provided.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html#cfn-quicksight-template-integerparameterdeclaration-defaultvalues
	//
	DefaultValues interface{} `field:"optional" json:"defaultValues" yaml:"defaultValues"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html#cfn-quicksight-template-integerparameterdeclaration-mappeddatasetparameters
	//
	MappedDataSetParameters interface{} `field:"optional" json:"mappedDataSetParameters" yaml:"mappedDataSetParameters"`
	// The name of the parameter that is being declared.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html#cfn-quicksight-template-integerparameterdeclaration-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The value type determines whether the parameter is a single-value or multi-value parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html#cfn-quicksight-template-integerparameterdeclaration-parametervaluetype
	//
	ParameterValueType *string `field:"optional" json:"parameterValueType" yaml:"parameterValueType"`
	// A parameter declaration for the `Integer` data type.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-integerparameterdeclaration.html#cfn-quicksight-template-integerparameterdeclaration-valuewhenunset
	//
	ValueWhenUnset interface{} `field:"optional" json:"valueWhenUnset" yaml:"valueWhenUnset"`
}

