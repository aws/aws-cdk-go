package awsquicksight


// A transform operation that filters rows based on a condition.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const filterOperationProperty: quicksight.CfnDataSetPropsMixin.FilterOperationProperty = {
//     conditionExpression: 'conditionExpression',
//     dateFilterCondition: {
//       columnName: 'columnName',
//       comparisonFilterCondition: {
//         operator: 'operator',
//         value: {
//           staticValue: 'staticValue',
//         },
//       },
//       rangeFilterCondition: {
//         includeMaximum: false,
//         includeMinimum: false,
//         rangeMaximum: {
//           staticValue: 'staticValue',
//         },
//         rangeMinimum: {
//           staticValue: 'staticValue',
//         },
//       },
//     },
//     numericFilterCondition: {
//       columnName: 'columnName',
//       comparisonFilterCondition: {
//         operator: 'operator',
//         value: {
//           staticValue: 123,
//         },
//       },
//       rangeFilterCondition: {
//         includeMaximum: false,
//         includeMinimum: false,
//         rangeMaximum: {
//           staticValue: 123,
//         },
//         rangeMinimum: {
//           staticValue: 123,
//         },
//       },
//     },
//     stringFilterCondition: {
//       columnName: 'columnName',
//       comparisonFilterCondition: {
//         operator: 'operator',
//         value: {
//           staticValue: 'staticValue',
//         },
//       },
//       listFilterCondition: {
//         operator: 'operator',
//         values: {
//           staticValues: ['staticValues'],
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filteroperation.html
//
type CfnDataSetPropsMixin_FilterOperationProperty struct {
	// An expression that must evaluate to a Boolean value.
	//
	// Rows for which the expression evaluates to true are kept in the dataset.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filteroperation.html#cfn-quicksight-dataset-filteroperation-conditionexpression
	//
	ConditionExpression *string `field:"optional" json:"conditionExpression" yaml:"conditionExpression"`
	// A date-based filter condition within a filter operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filteroperation.html#cfn-quicksight-dataset-filteroperation-datefiltercondition
	//
	DateFilterCondition interface{} `field:"optional" json:"dateFilterCondition" yaml:"dateFilterCondition"`
	// A numeric-based filter condition within a filter operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filteroperation.html#cfn-quicksight-dataset-filteroperation-numericfiltercondition
	//
	NumericFilterCondition interface{} `field:"optional" json:"numericFilterCondition" yaml:"numericFilterCondition"`
	// A string-based filter condition within a filter operation.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dataset-filteroperation.html#cfn-quicksight-dataset-filteroperation-stringfiltercondition
	//
	StringFilterCondition interface{} `field:"optional" json:"stringFilterCondition" yaml:"stringFilterCondition"`
}

