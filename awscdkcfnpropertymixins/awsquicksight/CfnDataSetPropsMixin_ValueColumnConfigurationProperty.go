package awsquicksight


// Configuration for how to handle value columns in pivot operations, including aggregation settings.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const valueColumnConfigurationProperty: quicksight.CfnDataSetPropsMixin.ValueColumnConfigurationProperty = {
//     aggregationFunction: {
//       listAggregation: {
//         distinct: false,
//         inputColumnName: 'inputColumnName',
//         separator: 'separator',
//       },
//       percentileAggregation: {
//         inputColumnName: 'inputColumnName',
//         percentileValue: 123,
//       },
//       simpleAggregation: {
//         functionType: 'functionType',
//         inputColumnName: 'inputColumnName',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-valuecolumnconfiguration.html
//
type CfnDataSetPropsMixin_ValueColumnConfigurationProperty struct {
	// The aggregation function to apply when multiple values map to the same pivoted cell.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-valuecolumnconfiguration.html#cfn-quicksight-dataset-valuecolumnconfiguration-aggregationfunction
	//
	AggregationFunction interface{} `field:"optional" json:"aggregationFunction" yaml:"aggregationFunction"`
}

