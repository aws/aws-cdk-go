package awsquicksight


// A list of default values for a given string dataset parameter type.
//
// This structure only accepts static values.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const stringDatasetParameterDefaultValuesProperty: quicksight.CfnDataSetPropsMixin.StringDatasetParameterDefaultValuesProperty = {
//     staticValues: ['staticValues'],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-stringdatasetparameterdefaultvalues.html
//
type CfnDataSetPropsMixin_StringDatasetParameterDefaultValuesProperty struct {
	// A list of static default values for a given string parameter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-stringdatasetparameterdefaultvalues.html#cfn-quicksight-dataset-stringdatasetparameterdefaultvalues-staticvalues
	//
	StaticValues *[]*string `field:"optional" json:"staticValues" yaml:"staticValues"`
}

