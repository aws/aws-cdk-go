package awsquicksight


// The sort configuration for a `PivotTableVisual` .
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pivotTableSortConfigurationProperty: quicksight.CfnDashboardPropsMixin.PivotTableSortConfigurationProperty = {
//     fieldSortOptions: [{
//       fieldId: 'fieldId',
//       sortBy: {
//         column: {
//           aggregationFunction: {
//             attributeAggregationFunction: {
//               simpleAttributeAggregation: 'simpleAttributeAggregation',
//               valueForMultipleValues: 'valueForMultipleValues',
//             },
//             categoricalAggregationFunction: 'categoricalAggregationFunction',
//             dateAggregationFunction: 'dateAggregationFunction',
//             numericalAggregationFunction: {
//               percentileAggregation: {
//                 percentileValue: 123,
//               },
//               simpleNumericalAggregation: 'simpleNumericalAggregation',
//             },
//           },
//           direction: 'direction',
//           sortBy: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//         },
//         dataPath: {
//           direction: 'direction',
//           sortPaths: [{
//             dataPathType: {
//               pivotTableDataPathType: 'pivotTableDataPathType',
//             },
//             fieldId: 'fieldId',
//             fieldValue: 'fieldValue',
//           }],
//         },
//         field: {
//           direction: 'direction',
//           fieldId: 'fieldId',
//         },
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottablesortconfiguration.html
//
type CfnDashboardPropsMixin_PivotTableSortConfigurationProperty struct {
	// The field sort options for a pivot table sort configuration.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pivottablesortconfiguration.html#cfn-quicksight-dashboard-pivottablesortconfiguration-fieldsortoptions
	//
	FieldSortOptions interface{} `field:"optional" json:"fieldSortOptions" yaml:"fieldSortOptions"`
}

