package awsquicksight


// A `Layout` defines the placement of elements within a sheet.
//
// For more information, see [Types of layout](https://docs.aws.amazon.com/quicksight/latest/user/types-of-layout.html) in the *Amazon Quick Suite User Guide* .
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const layoutProperty: quicksight.CfnDashboardPropsMixin.LayoutProperty = {
//     configuration: {
//       freeFormLayout: {
//         canvasSizeOptions: {
//           screenCanvasSizeOptions: {
//             optimizedViewPortWidth: 'optimizedViewPortWidth',
//           },
//         },
//         elements: [{
//           backgroundStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           borderRadius: 'borderRadius',
//           borderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//           elementId: 'elementId',
//           elementType: 'elementType',
//           height: 'height',
//           loadingAnimation: {
//             visibility: 'visibility',
//           },
//           padding: 'padding',
//           renderingRules: [{
//             configurationOverrides: {
//               visibility: 'visibility',
//             },
//             expression: 'expression',
//           }],
//           selectedBorderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//           visibility: 'visibility',
//           width: 'width',
//           xAxisLocation: 'xAxisLocation',
//           yAxisLocation: 'yAxisLocation',
//         }],
//         groups: [{
//           id: 'id',
//           members: [{
//             id: 'id',
//             type: 'type',
//           }],
//         }],
//       },
//       gridLayout: {
//         canvasSizeOptions: {
//           screenCanvasSizeOptions: {
//             optimizedViewPortWidth: 'optimizedViewPortWidth',
//             resizeOption: 'resizeOption',
//           },
//         },
//         elements: [{
//           backgroundStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           borderRadius: 'borderRadius',
//           borderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//           columnIndex: 123,
//           columnSpan: 123,
//           elementId: 'elementId',
//           elementType: 'elementType',
//           loadingAnimation: {
//             visibility: 'visibility',
//           },
//           padding: 'padding',
//           rowIndex: 123,
//           rowSpan: 123,
//           selectedBorderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//             width: 'width',
//           },
//         }],
//       },
//       sectionBasedLayout: {
//         bodySections: [{
//           content: {
//             layout: {
//               freeFormLayout: {
//                 elements: [{
//                   backgroundStyle: {
//                     color: 'color',
//                     visibility: 'visibility',
//                   },
//                   borderRadius: 'borderRadius',
//                   borderStyle: {
//                     color: 'color',
//                     visibility: 'visibility',
//                     width: 'width',
//                   },
//                   elementId: 'elementId',
//                   elementType: 'elementType',
//                   height: 'height',
//                   loadingAnimation: {
//                     visibility: 'visibility',
//                   },
//                   padding: 'padding',
//                   renderingRules: [{
//                     configurationOverrides: {
//                       visibility: 'visibility',
//                     },
//                     expression: 'expression',
//                   }],
//                   selectedBorderStyle: {
//                     color: 'color',
//                     visibility: 'visibility',
//                     width: 'width',
//                   },
//                   visibility: 'visibility',
//                   width: 'width',
//                   xAxisLocation: 'xAxisLocation',
//                   yAxisLocation: 'yAxisLocation',
//                 }],
//               },
//             },
//           },
//           pageBreakConfiguration: {
//             after: {
//               status: 'status',
//             },
//           },
//           repeatConfiguration: {
//             dimensionConfigurations: [{
//               dynamicCategoryDimensionConfiguration: {
//                 column: {
//                   columnName: 'columnName',
//                   dataSetIdentifier: 'dataSetIdentifier',
//                   topicIdentifier: 'topicIdentifier',
//                 },
//                 limit: 123,
//                 sortByMetrics: [{
//                   aggregationFunction: {
//                     attributeAggregationFunction: {
//                       simpleAttributeAggregation: 'simpleAttributeAggregation',
//                       valueForMultipleValues: 'valueForMultipleValues',
//                     },
//                     categoricalAggregationFunction: 'categoricalAggregationFunction',
//                     dateAggregationFunction: 'dateAggregationFunction',
//                     numericalAggregationFunction: {
//                       percentileAggregation: {
//                         percentileValue: 123,
//                       },
//                       simpleNumericalAggregation: 'simpleNumericalAggregation',
//                     },
//                   },
//                   direction: 'direction',
//                   sortBy: {
//                     columnName: 'columnName',
//                     dataSetIdentifier: 'dataSetIdentifier',
//                     topicIdentifier: 'topicIdentifier',
//                   },
//                 }],
//               },
//               dynamicNumericDimensionConfiguration: {
//                 column: {
//                   columnName: 'columnName',
//                   dataSetIdentifier: 'dataSetIdentifier',
//                   topicIdentifier: 'topicIdentifier',
//                 },
//                 limit: 123,
//                 sortByMetrics: [{
//                   aggregationFunction: {
//                     attributeAggregationFunction: {
//                       simpleAttributeAggregation: 'simpleAttributeAggregation',
//                       valueForMultipleValues: 'valueForMultipleValues',
//                     },
//                     categoricalAggregationFunction: 'categoricalAggregationFunction',
//                     dateAggregationFunction: 'dateAggregationFunction',
//                     numericalAggregationFunction: {
//                       percentileAggregation: {
//                         percentileValue: 123,
//                       },
//                       simpleNumericalAggregation: 'simpleNumericalAggregation',
//                     },
//                   },
//                   direction: 'direction',
//                   sortBy: {
//                     columnName: 'columnName',
//                     dataSetIdentifier: 'dataSetIdentifier',
//                     topicIdentifier: 'topicIdentifier',
//                   },
//                 }],
//               },
//             }],
//             nonRepeatingVisuals: ['nonRepeatingVisuals'],
//             pageBreakConfiguration: {
//               after: {
//                 status: 'status',
//               },
//             },
//           },
//           sectionId: 'sectionId',
//           style: {
//             height: 'height',
//             padding: {
//               bottom: 'bottom',
//               left: 'left',
//               right: 'right',
//               top: 'top',
//             },
//           },
//         }],
//         canvasSizeOptions: {
//           paperCanvasSizeOptions: {
//             paperMargin: {
//               bottom: 'bottom',
//               left: 'left',
//               right: 'right',
//               top: 'top',
//             },
//             paperOrientation: 'paperOrientation',
//             paperSize: 'paperSize',
//           },
//         },
//         footerSections: [{
//           layout: {
//             freeFormLayout: {
//               elements: [{
//                 backgroundStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                 },
//                 borderRadius: 'borderRadius',
//                 borderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                   width: 'width',
//                 },
//                 elementId: 'elementId',
//                 elementType: 'elementType',
//                 height: 'height',
//                 loadingAnimation: {
//                   visibility: 'visibility',
//                 },
//                 padding: 'padding',
//                 renderingRules: [{
//                   configurationOverrides: {
//                     visibility: 'visibility',
//                   },
//                   expression: 'expression',
//                 }],
//                 selectedBorderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                   width: 'width',
//                 },
//                 visibility: 'visibility',
//                 width: 'width',
//                 xAxisLocation: 'xAxisLocation',
//                 yAxisLocation: 'yAxisLocation',
//               }],
//             },
//           },
//           sectionId: 'sectionId',
//           style: {
//             height: 'height',
//             padding: {
//               bottom: 'bottom',
//               left: 'left',
//               right: 'right',
//               top: 'top',
//             },
//           },
//         }],
//         headerSections: [{
//           layout: {
//             freeFormLayout: {
//               elements: [{
//                 backgroundStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                 },
//                 borderRadius: 'borderRadius',
//                 borderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                   width: 'width',
//                 },
//                 elementId: 'elementId',
//                 elementType: 'elementType',
//                 height: 'height',
//                 loadingAnimation: {
//                   visibility: 'visibility',
//                 },
//                 padding: 'padding',
//                 renderingRules: [{
//                   configurationOverrides: {
//                     visibility: 'visibility',
//                   },
//                   expression: 'expression',
//                 }],
//                 selectedBorderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                   width: 'width',
//                 },
//                 visibility: 'visibility',
//                 width: 'width',
//                 xAxisLocation: 'xAxisLocation',
//                 yAxisLocation: 'yAxisLocation',
//               }],
//             },
//           },
//           sectionId: 'sectionId',
//           style: {
//             height: 'height',
//             padding: {
//               bottom: 'bottom',
//               left: 'left',
//               right: 'right',
//               top: 'top',
//             },
//           },
//         }],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-layout.html
//
type CfnDashboardPropsMixin_LayoutProperty struct {
	// The configuration that determines what the type of layout for a sheet.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-layout.html#cfn-quicksight-dashboard-layout-configuration
	//
	Configuration interface{} `field:"optional" json:"configuration" yaml:"configuration"`
}

