package awsquicksight


// A transform operation that overrides the dataset parameter values that are defined in another dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const overrideDatasetParameterOperationProperty: quicksight.CfnDataSetPropsMixin.OverrideDatasetParameterOperationProperty = {
//     newDefaultValues: {
//       dateTimeStaticValues: ['dateTimeStaticValues'],
//       decimalStaticValues: [123],
//       integerStaticValues: [123],
//       stringStaticValues: ['stringStaticValues'],
//     },
//     newParameterName: 'newParameterName',
//     parameterName: 'parameterName',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-overridedatasetparameteroperation.html
//
type CfnDataSetPropsMixin_OverrideDatasetParameterOperationProperty struct {
	// The new default values for the parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-overridedatasetparameteroperation.html#cfn-quicksight-dataset-overridedatasetparameteroperation-newdefaultvalues
	//
	NewDefaultValues interface{} `field:"optional" json:"newDefaultValues" yaml:"newDefaultValues"`
	// The new name for the parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-overridedatasetparameteroperation.html#cfn-quicksight-dataset-overridedatasetparameteroperation-newparametername
	//
	NewParameterName *string `field:"optional" json:"newParameterName" yaml:"newParameterName"`
	// The name of the parameter to be overridden with different values.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-overridedatasetparameteroperation.html#cfn-quicksight-dataset-overridedatasetparameteroperation-parametername
	//
	ParameterName *string `field:"optional" json:"parameterName" yaml:"parameterName"`
}

