package awsquicksight


// The configuration of a body section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const bodySectionConfigurationProperty: quicksight.CfnDashboardPropsMixin.BodySectionConfigurationProperty = {
//     content: {
//       layout: {
//         freeFormLayout: {
//           elements: [{
//             backgroundStyle: {
//               color: 'color',
//               visibility: 'visibility',
//             },
//             borderRadius: 'borderRadius',
//             borderStyle: {
//               color: 'color',
//               visibility: 'visibility',
//               width: 'width',
//             },
//             elementId: 'elementId',
//             elementType: 'elementType',
//             height: 'height',
//             loadingAnimation: {
//               visibility: 'visibility',
//             },
//             padding: 'padding',
//             renderingRules: [{
//               configurationOverrides: {
//                 visibility: 'visibility',
//               },
//               expression: 'expression',
//             }],
//             selectedBorderStyle: {
//               color: 'color',
//               visibility: 'visibility',
//               width: 'width',
//             },
//             visibility: 'visibility',
//             width: 'width',
//             xAxisLocation: 'xAxisLocation',
//             yAxisLocation: 'yAxisLocation',
//           }],
//         },
//       },
//     },
//     pageBreakConfiguration: {
//       after: {
//         status: 'status',
//       },
//     },
//     repeatConfiguration: {
//       dimensionConfigurations: [{
//         dynamicCategoryDimensionConfiguration: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           limit: 123,
//           sortByMetrics: [{
//             aggregationFunction: {
//               attributeAggregationFunction: {
//                 simpleAttributeAggregation: 'simpleAttributeAggregation',
//                 valueForMultipleValues: 'valueForMultipleValues',
//               },
//               categoricalAggregationFunction: 'categoricalAggregationFunction',
//               dateAggregationFunction: 'dateAggregationFunction',
//               numericalAggregationFunction: {
//                 percentileAggregation: {
//                   percentileValue: 123,
//                 },
//                 simpleNumericalAggregation: 'simpleNumericalAggregation',
//               },
//             },
//             direction: 'direction',
//             sortBy: {
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             },
//           }],
//         },
//         dynamicNumericDimensionConfiguration: {
//           column: {
//             columnName: 'columnName',
//             dataSetIdentifier: 'dataSetIdentifier',
//             topicIdentifier: 'topicIdentifier',
//           },
//           limit: 123,
//           sortByMetrics: [{
//             aggregationFunction: {
//               attributeAggregationFunction: {
//                 simpleAttributeAggregation: 'simpleAttributeAggregation',
//                 valueForMultipleValues: 'valueForMultipleValues',
//               },
//               categoricalAggregationFunction: 'categoricalAggregationFunction',
//               dateAggregationFunction: 'dateAggregationFunction',
//               numericalAggregationFunction: {
//                 percentileAggregation: {
//                   percentileValue: 123,
//                 },
//                 simpleNumericalAggregation: 'simpleNumericalAggregation',
//               },
//             },
//             direction: 'direction',
//             sortBy: {
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             },
//           }],
//         },
//       }],
//       nonRepeatingVisuals: ['nonRepeatingVisuals'],
//       pageBreakConfiguration: {
//         after: {
//           status: 'status',
//         },
//       },
//     },
//     sectionId: 'sectionId',
//     style: {
//       height: 'height',
//       padding: {
//         bottom: 'bottom',
//         left: 'left',
//         right: 'right',
//         top: 'top',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html
//
type CfnDashboardPropsMixin_BodySectionConfigurationProperty struct {
	// The configuration of content in a body section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html#cfn-quicksight-dashboard-bodysectionconfiguration-content
	//
	Content interface{} `field:"optional" json:"content" yaml:"content"`
	// The configuration of a page break for a section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html#cfn-quicksight-dashboard-bodysectionconfiguration-pagebreakconfiguration
	//
	PageBreakConfiguration interface{} `field:"optional" json:"pageBreakConfiguration" yaml:"pageBreakConfiguration"`
	// Describes the configurations that are required to declare a section as repeating.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html#cfn-quicksight-dashboard-bodysectionconfiguration-repeatconfiguration
	//
	RepeatConfiguration interface{} `field:"optional" json:"repeatConfiguration" yaml:"repeatConfiguration"`
	// The unique identifier of a body section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html#cfn-quicksight-dashboard-bodysectionconfiguration-sectionid
	//
	SectionId *string `field:"optional" json:"sectionId" yaml:"sectionId"`
	// The style options of a body section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-bodysectionconfiguration.html#cfn-quicksight-dashboard-bodysectionconfiguration-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
}

