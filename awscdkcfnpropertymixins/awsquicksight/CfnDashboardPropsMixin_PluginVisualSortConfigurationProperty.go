package awsquicksight


// Determines how the plugin visual sorts the data during query.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const pluginVisualSortConfigurationProperty: quicksight.CfnDashboardPropsMixin.PluginVisualSortConfigurationProperty = {
//     pluginVisualTableQuerySort: {
//       itemsLimitConfiguration: {
//         itemsLimit: 123,
//       },
//       rowSort: [{
//         columnSort: {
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
//         fieldSort: {
//           direction: 'direction',
//           fieldId: 'fieldId',
//         },
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pluginvisualsortconfiguration.html
//
type CfnDashboardPropsMixin_PluginVisualSortConfigurationProperty struct {
	// The table query sorting options for the plugin visual.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-pluginvisualsortconfiguration.html#cfn-quicksight-dashboard-pluginvisualsortconfiguration-pluginvisualtablequerysort
	//
	PluginVisualTableQuerySort interface{} `field:"optional" json:"pluginVisualTableQuerySort" yaml:"pluginVisualTableQuerySort"`
}

