package awsquicksight


// A filter condition for date columns, supporting both comparison and range-based filtering.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataSetDateFilterConditionProperty: quicksight.CfnDataSetPropsMixin.DataSetDateFilterConditionProperty = {
//     columnName: 'columnName',
//     comparisonFilterCondition: {
//       operator: 'operator',
//       value: {
//         staticValue: 'staticValue',
//       },
//     },
//     rangeFilterCondition: {
//       includeMaximum: false,
//       includeMinimum: false,
//       rangeMaximum: {
//         staticValue: 'staticValue',
//       },
//       rangeMinimum: {
//         staticValue: 'staticValue',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetdatefiltercondition.html
//
type CfnDataSetPropsMixin_DataSetDateFilterConditionProperty struct {
	// The name of the date column to filter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetdatefiltercondition.html#cfn-quicksight-dataset-datasetdatefiltercondition-columnname
	//
	ColumnName *string `field:"optional" json:"columnName" yaml:"columnName"`
	// A comparison-based filter condition for the date column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetdatefiltercondition.html#cfn-quicksight-dataset-datasetdatefiltercondition-comparisonfiltercondition
	//
	ComparisonFilterCondition interface{} `field:"optional" json:"comparisonFilterCondition" yaml:"comparisonFilterCondition"`
	// A range-based filter condition for the date column, filtering values between minimum and maximum dates.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-datasetdatefiltercondition.html#cfn-quicksight-dataset-datasetdatefiltercondition-rangefiltercondition
	//
	RangeFilterCondition interface{} `field:"optional" json:"rangeFilterCondition" yaml:"rangeFilterCondition"`
}

