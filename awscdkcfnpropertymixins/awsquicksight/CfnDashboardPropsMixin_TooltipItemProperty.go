package awsquicksight


// The tooltip.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const tooltipItemProperty: quicksight.CfnDashboardPropsMixin.TooltipItemProperty = {
//     columnTooltipItem: {
//       aggregation: {
//         attributeAggregationFunction: {
//           simpleAttributeAggregation: 'simpleAttributeAggregation',
//           valueForMultipleValues: 'valueForMultipleValues',
//         },
//         categoricalAggregationFunction: 'categoricalAggregationFunction',
//         dateAggregationFunction: 'dateAggregationFunction',
//         numericalAggregationFunction: {
//           percentileAggregation: {
//             percentileValue: 123,
//           },
//           simpleNumericalAggregation: 'simpleNumericalAggregation',
//         },
//       },
//       column: {
//         columnName: 'columnName',
//         dataSetIdentifier: 'dataSetIdentifier',
//         topicIdentifier: 'topicIdentifier',
//       },
//       label: 'label',
//       tooltipTarget: 'tooltipTarget',
//       visibility: 'visibility',
//     },
//     fieldTooltipItem: {
//       fieldId: 'fieldId',
//       label: 'label',
//       tooltipTarget: 'tooltipTarget',
//       visibility: 'visibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipitem.html
//
type CfnDashboardPropsMixin_TooltipItemProperty struct {
	// The tooltip item for the columns that are not part of a field well.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipitem.html#cfn-quicksight-dashboard-tooltipitem-columntooltipitem
	//
	ColumnTooltipItem interface{} `field:"optional" json:"columnTooltipItem" yaml:"columnTooltipItem"`
	// The tooltip item for the fields.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-tooltipitem.html#cfn-quicksight-dashboard-tooltipitem-fieldtooltipitem
	//
	FieldTooltipItem interface{} `field:"optional" json:"fieldTooltipItem" yaml:"fieldTooltipItem"`
}

