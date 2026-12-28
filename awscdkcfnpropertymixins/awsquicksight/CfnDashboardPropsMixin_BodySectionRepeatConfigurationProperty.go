package awsquicksight


// Describes the configurations that are required to declare a section as repeating.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const bodySectionRepeatConfigurationProperty: quicksight.CfnDashboardPropsMixin.BodySectionRepeatConfigurationProperty = {
//     dimensionConfigurations: [{
//       dynamicCategoryDimensionConfiguration: {
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         limit: 123,
//         sortByMetrics: [{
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
//         }],
//       },
//       dynamicNumericDimensionConfiguration: {
//         column: {
//           columnName: 'columnName',
//           dataSetIdentifier: 'dataSetIdentifier',
//           topicIdentifier: 'topicIdentifier',
//         },
//         limit: 123,
//         sortByMetrics: [{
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
//         }],
//       },
//     }],
//     nonRepeatingVisuals: ['nonRepeatingVisuals'],
//     pageBreakConfiguration: {
//       after: {
//         status: 'status',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionrepeatconfiguration.html
//
type CfnDashboardPropsMixin_BodySectionRepeatConfigurationProperty struct {
	// List of `BodySectionRepeatDimensionConfiguration` values that describe the dataset column and constraints for the column used to repeat the contents of a section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionrepeatconfiguration.html#cfn-quicksight-dashboard-bodysectionrepeatconfiguration-dimensionconfigurations
	//
	DimensionConfigurations interface{} `field:"optional" json:"dimensionConfigurations" yaml:"dimensionConfigurations"`
	// List of visuals to exclude from repetition in repeating sections.
	//
	// The visuals will render identically, and ignore the repeating configurations in all repeating instances.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionrepeatconfiguration.html#cfn-quicksight-dashboard-bodysectionrepeatconfiguration-nonrepeatingvisuals
	//
	NonRepeatingVisuals *[]*string `field:"optional" json:"nonRepeatingVisuals" yaml:"nonRepeatingVisuals"`
	// Page break configuration to apply for each repeating instance.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionrepeatconfiguration.html#cfn-quicksight-dashboard-bodysectionrepeatconfiguration-pagebreakconfiguration
	//
	PageBreakConfiguration interface{} `field:"optional" json:"pageBreakConfiguration" yaml:"pageBreakConfiguration"`
}

