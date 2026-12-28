package awsquicksight


// The parameter declarations of the dataset.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const datasetParameterProperty: quicksight.CfnDataSetPropsMixin.DatasetParameterProperty = {
//     dateTimeDatasetParameter: {
//       defaultValues: {
//         staticValues: ['staticValues'],
//       },
//       id: 'id',
//       name: 'name',
//       timeGranularity: 'timeGranularity',
//       valueType: 'valueType',
//     },
//     decimalDatasetParameter: {
//       defaultValues: {
//         staticValues: [123],
//       },
//       id: 'id',
//       name: 'name',
//       valueType: 'valueType',
//     },
//     integerDatasetParameter: {
//       defaultValues: {
//         staticValues: [123],
//       },
//       id: 'id',
//       name: 'name',
//       valueType: 'valueType',
//     },
//     stringDatasetParameter: {
//       defaultValues: {
//         staticValues: ['staticValues'],
//       },
//       id: 'id',
//       name: 'name',
//       valueType: 'valueType',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetparameter.html
//
type CfnDataSetPropsMixin_DatasetParameterProperty struct {
	// A date time parameter that is created in the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetparameter.html#cfn-quicksight-dataset-datasetparameter-datetimedatasetparameter
	//
	DateTimeDatasetParameter interface{} `field:"optional" json:"dateTimeDatasetParameter" yaml:"dateTimeDatasetParameter"`
	// A decimal parameter that is created in the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetparameter.html#cfn-quicksight-dataset-datasetparameter-decimaldatasetparameter
	//
	DecimalDatasetParameter interface{} `field:"optional" json:"decimalDatasetParameter" yaml:"decimalDatasetParameter"`
	// An integer parameter that is created in the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetparameter.html#cfn-quicksight-dataset-datasetparameter-integerdatasetparameter
	//
	IntegerDatasetParameter interface{} `field:"optional" json:"integerDatasetParameter" yaml:"integerDatasetParameter"`
	// A string parameter that is created in the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetparameter.html#cfn-quicksight-dataset-datasetparameter-stringdatasetparameter
	//
	StringDatasetParameter interface{} `field:"optional" json:"stringDatasetParameter" yaml:"stringDatasetParameter"`
}

