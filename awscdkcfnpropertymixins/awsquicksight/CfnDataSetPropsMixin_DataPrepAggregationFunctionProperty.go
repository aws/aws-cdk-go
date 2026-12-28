package awsquicksight


// Defines the type of aggregation function to apply to data during data preparation, supporting simple and list aggregations.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const dataPrepAggregationFunctionProperty: quicksight.CfnDataSetPropsMixin.DataPrepAggregationFunctionProperty = {
//     listAggregation: {
//       distinct: false,
//       inputColumnName: 'inputColumnName',
//       separator: 'separator',
//     },
//     percentileAggregation: {
//       inputColumnName: 'inputColumnName',
//       percentileValue: 123,
//     },
//     simpleAggregation: {
//       functionType: 'functionType',
//       inputColumnName: 'inputColumnName',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepaggregationfunction.html
//
type CfnDataSetPropsMixin_DataPrepAggregationFunctionProperty struct {
	// A list aggregation function that concatenates values from multiple rows into a single delimited string.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepaggregationfunction.html#cfn-quicksight-dataset-dataprepaggregationfunction-listaggregation
	//
	ListAggregation interface{} `field:"optional" json:"listAggregation" yaml:"listAggregation"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepaggregationfunction.html#cfn-quicksight-dataset-dataprepaggregationfunction-percentileaggregation
	//
	PercentileAggregation interface{} `field:"optional" json:"percentileAggregation" yaml:"percentileAggregation"`
	// A simple aggregation function such as `SUM` , `COUNT` , `AVERAGE` , `MIN` , `MAX` , `MEDIAN` , `VARIANCE` , or `STANDARD_DEVIATION` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-dataprepaggregationfunction.html#cfn-quicksight-dataset-dataprepaggregationfunction-simpleaggregation
	//
	SimpleAggregation interface{} `field:"optional" json:"simpleAggregation" yaml:"simpleAggregation"`
}

