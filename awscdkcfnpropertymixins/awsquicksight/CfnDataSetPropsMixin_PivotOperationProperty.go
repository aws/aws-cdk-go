package awsquicksight


// A transform operation that pivots data by converting row values into columns.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotOperationProperty: quicksight.CfnDataSetPropsMixin.PivotOperationProperty = {
//     alias: 'alias',
//     groupByColumnNames: ['groupByColumnNames'],
//     pivotConfiguration: {
//       labelColumnName: 'labelColumnName',
//       pivotedLabels: [{
//         labelName: 'labelName',
//         newColumnId: 'newColumnId',
//         newColumnName: 'newColumnName',
//       }],
//     },
//     source: {
//       columnIdMappings: [{
//         sourceColumnId: 'sourceColumnId',
//         targetColumnId: 'targetColumnId',
//       }],
//       transformOperationId: 'transformOperationId',
//     },
//     valueColumnConfiguration: {
//       aggregationFunction: {
//         listAggregation: {
//           distinct: false,
//           inputColumnName: 'inputColumnName',
//           separator: 'separator',
//         },
//         percentileAggregation: {
//           inputColumnName: 'inputColumnName',
//           percentileValue: 123,
//         },
//         simpleAggregation: {
//           functionType: 'functionType',
//           inputColumnName: 'inputColumnName',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html
//
type CfnDataSetPropsMixin_PivotOperationProperty struct {
	// Alias for this operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html#cfn-quicksight-dataset-pivotoperation-alias
	//
	Alias *string `field:"optional" json:"alias" yaml:"alias"`
	// The list of column names to group by when performing the pivot operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html#cfn-quicksight-dataset-pivotoperation-groupbycolumnnames
	//
	GroupByColumnNames *[]*string `field:"optional" json:"groupByColumnNames" yaml:"groupByColumnNames"`
	// Configuration that specifies which labels to pivot and how to structure the resulting columns.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html#cfn-quicksight-dataset-pivotoperation-pivotconfiguration
	//
	PivotConfiguration interface{} `field:"optional" json:"pivotConfiguration" yaml:"pivotConfiguration"`
	// The source transform operation that provides input data for pivoting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html#cfn-quicksight-dataset-pivotoperation-source
	//
	Source interface{} `field:"optional" json:"source" yaml:"source"`
	// Configuration for how to aggregate values when multiple rows map to the same pivoted column.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-pivotoperation.html#cfn-quicksight-dataset-pivotoperation-valuecolumnconfiguration
	//
	ValueColumnConfiguration interface{} `field:"optional" json:"valueColumnConfiguration" yaml:"valueColumnConfiguration"`
}

