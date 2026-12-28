package awsquicksight


// The configuration for a section-based layout.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sectionBasedLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.SectionBasedLayoutConfigurationProperty = {
//     bodySections: [{
//       content: {
//         layout: {
//           freeFormLayout: {
//             elements: [{
//               backgroundStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               borderRadius: 'borderRadius',
//               borderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//                 width: 'width',
//               },
//               elementId: 'elementId',
//               elementType: 'elementType',
//               height: 'height',
//               loadingAnimation: {
//                 visibility: 'visibility',
//               },
//               padding: 'padding',
//               renderingRules: [{
//                 configurationOverrides: {
//                   visibility: 'visibility',
//                 },
//                 expression: 'expression',
//               }],
//               selectedBorderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//                 width: 'width',
//               },
//               visibility: 'visibility',
//               width: 'width',
//               xAxisLocation: 'xAxisLocation',
//               yAxisLocation: 'yAxisLocation',
//             }],
//           },
//         },
//       },
//       pageBreakConfiguration: {
//         after: {
//           status: 'status',
//         },
//       },
//       repeatConfiguration: {
//         dimensionConfigurations: [{
//           dynamicCategoryDimensionConfiguration: {
//             column: {
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             },
//             limit: 123,
//             sortByMetrics: [{
//               aggregationFunction: {
//                 attributeAggregationFunction: {
//                   simpleAttributeAggregation: 'simpleAttributeAggregation',
//                   valueForMultipleValues: 'valueForMultipleValues',
//                 },
//                 categoricalAggregationFunction: 'categoricalAggregationFunction',
//                 dateAggregationFunction: 'dateAggregationFunction',
//                 numericalAggregationFunction: {
//                   percentileAggregation: {
//                     percentileValue: 123,
//                   },
//                   simpleNumericalAggregation: 'simpleNumericalAggregation',
//                 },
//               },
//               direction: 'direction',
//               sortBy: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//             }],
//           },
//           dynamicNumericDimensionConfiguration: {
//             column: {
//               columnName: 'columnName',
//               dataSetIdentifier: 'dataSetIdentifier',
//               topicIdentifier: 'topicIdentifier',
//             },
//             limit: 123,
//             sortByMetrics: [{
//               aggregationFunction: {
//                 attributeAggregationFunction: {
//                   simpleAttributeAggregation: 'simpleAttributeAggregation',
//                   valueForMultipleValues: 'valueForMultipleValues',
//                 },
//                 categoricalAggregationFunction: 'categoricalAggregationFunction',
//                 dateAggregationFunction: 'dateAggregationFunction',
//                 numericalAggregationFunction: {
//                   percentileAggregation: {
//                     percentileValue: 123,
//                   },
//                   simpleNumericalAggregation: 'simpleNumericalAggregation',
//                 },
//               },
//               direction: 'direction',
//               sortBy: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//             }],
//           },
//         }],
//         nonRepeatingVisuals: ['nonRepeatingVisuals'],
//         pageBreakConfiguration: {
//           after: {
//             status: 'status',
//           },
//         },
//       },
//       sectionId: 'sectionId',
//       style: {
//         height: 'height',
//         padding: {
//           bottom: 'bottom',
//           left: 'left',
//           right: 'right',
//           top: 'top',
//         },
//       },
//     }],
//     canvasSizeOptions: {
//       paperCanvasSizeOptions: {
//         paperMargin: {
//           bottom: 'bottom',
//           left: 'left',
//           right: 'right',
//           top: 'top',
//         },
//         paperOrientation: 'paperOrientation',
//         paperSize: 'paperSize',
//       },
//     },
//     footerSections: [{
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
//       sectionId: 'sectionId',
//       style: {
//         height: 'height',
//         padding: {
//           bottom: 'bottom',
//           left: 'left',
//           right: 'right',
//           top: 'top',
//         },
//       },
//     }],
//     headerSections: [{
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
//       sectionId: 'sectionId',
//       style: {
//         height: 'height',
//         padding: {
//           bottom: 'bottom',
//           left: 'left',
//           right: 'right',
//           top: 'top',
//         },
//       },
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutconfiguration.html
//
type CfnDashboardPropsMixin_SectionBasedLayoutConfigurationProperty struct {
	// A list of body section configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutconfiguration.html#cfn-quicksight-dashboard-sectionbasedlayoutconfiguration-bodysections
	//
	BodySections interface{} `field:"optional" json:"bodySections" yaml:"bodySections"`
	// The options for the canvas of a section-based layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutconfiguration.html#cfn-quicksight-dashboard-sectionbasedlayoutconfiguration-canvassizeoptions
	//
	CanvasSizeOptions interface{} `field:"optional" json:"canvasSizeOptions" yaml:"canvasSizeOptions"`
	// A list of footer section configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutconfiguration.html#cfn-quicksight-dashboard-sectionbasedlayoutconfiguration-footersections
	//
	FooterSections interface{} `field:"optional" json:"footerSections" yaml:"footerSections"`
	// A list of header section configurations.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionbasedlayoutconfiguration.html#cfn-quicksight-dashboard-sectionbasedlayoutconfiguration-headersections
	//
	HeaderSections interface{} `field:"optional" json:"headerSections" yaml:"headerSections"`
}

