package awsquicksight


// The configuration that determines what the type of layout will be used on a sheet.
//
// This is a union type structure. For this structure to be valid, only one of the attributes can be defined.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const layoutConfigurationProperty: quicksight.CfnTemplatePropsMixin.LayoutConfigurationProperty = {
//     freeFormLayout: {
//       canvasSizeOptions: {
//         screenCanvasSizeOptions: {
//           optimizedViewPortWidth: 'optimizedViewPortWidth',
//         },
//       },
//       elements: [{
//         backgroundStyle: {
//           color: 'color',
//           visibility: 'visibility',
//         },
//         borderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//         },
//         elementId: 'elementId',
//         elementType: 'elementType',
//         height: 'height',
//         loadingAnimation: {
//           visibility: 'visibility',
//         },
//         renderingRules: [{
//           configurationOverrides: {
//             visibility: 'visibility',
//           },
//           expression: 'expression',
//         }],
//         selectedBorderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//         },
//         visibility: 'visibility',
//         width: 'width',
//         xAxisLocation: 'xAxisLocation',
//         yAxisLocation: 'yAxisLocation',
//       }],
//       groups: [{
//         id: 'id',
//         members: [{
//           id: 'id',
//           type: 'type',
//         }],
//       }],
//     },
//     gridLayout: {
//       canvasSizeOptions: {
//         screenCanvasSizeOptions: {
//           optimizedViewPortWidth: 'optimizedViewPortWidth',
//           resizeOption: 'resizeOption',
//         },
//       },
//       elements: [{
//         backgroundStyle: {
//           color: 'color',
//           visibility: 'visibility',
//         },
//         borderRadius: 'borderRadius',
//         borderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//           width: 'width',
//         },
//         columnIndex: 123,
//         columnSpan: 123,
//         elementId: 'elementId',
//         elementType: 'elementType',
//         loadingAnimation: {
//           visibility: 'visibility',
//         },
//         padding: 'padding',
//         rowIndex: 123,
//         rowSpan: 123,
//         selectedBorderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//           width: 'width',
//         },
//       }],
//     },
//     sectionBasedLayout: {
//       bodySections: [{
//         content: {
//           layout: {
//             freeFormLayout: {
//               elements: [{
//                 backgroundStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                 },
//                 borderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                 },
//                 elementId: 'elementId',
//                 elementType: 'elementType',
//                 height: 'height',
//                 loadingAnimation: {
//                   visibility: 'visibility',
//                 },
//                 renderingRules: [{
//                   configurationOverrides: {
//                     visibility: 'visibility',
//                   },
//                   expression: 'expression',
//                 }],
//                 selectedBorderStyle: {
//                   color: 'color',
//                   visibility: 'visibility',
//                 },
//                 visibility: 'visibility',
//                 width: 'width',
//                 xAxisLocation: 'xAxisLocation',
//                 yAxisLocation: 'yAxisLocation',
//               }],
//             },
//           },
//         },
//         pageBreakConfiguration: {
//           after: {
//             status: 'status',
//           },
//         },
//         repeatConfiguration: {
//           dimensionConfigurations: [{
//             dynamicCategoryDimensionConfiguration: {
//               column: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//               limit: 123,
//               sortByMetrics: [{
//                 aggregationFunction: {
//                   attributeAggregationFunction: {
//                     simpleAttributeAggregation: 'simpleAttributeAggregation',
//                     valueForMultipleValues: 'valueForMultipleValues',
//                   },
//                   categoricalAggregationFunction: 'categoricalAggregationFunction',
//                   dateAggregationFunction: 'dateAggregationFunction',
//                   numericalAggregationFunction: {
//                     percentileAggregation: {
//                       percentileValue: 123,
//                     },
//                     simpleNumericalAggregation: 'simpleNumericalAggregation',
//                   },
//                 },
//                 direction: 'direction',
//                 sortBy: {
//                   columnName: 'columnName',
//                   dataSetIdentifier: 'dataSetIdentifier',
//                   topicIdentifier: 'topicIdentifier',
//                 },
//               }],
//             },
//             dynamicNumericDimensionConfiguration: {
//               column: {
//                 columnName: 'columnName',
//                 dataSetIdentifier: 'dataSetIdentifier',
//                 topicIdentifier: 'topicIdentifier',
//               },
//               limit: 123,
//               sortByMetrics: [{
//                 aggregationFunction: {
//                   attributeAggregationFunction: {
//                     simpleAttributeAggregation: 'simpleAttributeAggregation',
//                     valueForMultipleValues: 'valueForMultipleValues',
//                   },
//                   categoricalAggregationFunction: 'categoricalAggregationFunction',
//                   dateAggregationFunction: 'dateAggregationFunction',
//                   numericalAggregationFunction: {
//                     percentileAggregation: {
//                       percentileValue: 123,
//                     },
//                     simpleNumericalAggregation: 'simpleNumericalAggregation',
//                   },
//                 },
//                 direction: 'direction',
//                 sortBy: {
//                   columnName: 'columnName',
//                   dataSetIdentifier: 'dataSetIdentifier',
//                   topicIdentifier: 'topicIdentifier',
//                 },
//               }],
//             },
//           }],
//           nonRepeatingVisuals: ['nonRepeatingVisuals'],
//           pageBreakConfiguration: {
//             after: {
//               status: 'status',
//             },
//           },
//         },
//         sectionId: 'sectionId',
//         style: {
//           height: 'height',
//           padding: {
//             bottom: 'bottom',
//             left: 'left',
//             right: 'right',
//             top: 'top',
//           },
//         },
//       }],
//       canvasSizeOptions: {
//         paperCanvasSizeOptions: {
//           paperMargin: {
//             bottom: 'bottom',
//             left: 'left',
//             right: 'right',
//             top: 'top',
//           },
//           paperOrientation: 'paperOrientation',
//           paperSize: 'paperSize',
//         },
//       },
//       footerSections: [{
//         layout: {
//           freeFormLayout: {
//             elements: [{
//               backgroundStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               borderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               elementId: 'elementId',
//               elementType: 'elementType',
//               height: 'height',
//               loadingAnimation: {
//                 visibility: 'visibility',
//               },
//               renderingRules: [{
//                 configurationOverrides: {
//                   visibility: 'visibility',
//                 },
//                 expression: 'expression',
//               }],
//               selectedBorderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               visibility: 'visibility',
//               width: 'width',
//               xAxisLocation: 'xAxisLocation',
//               yAxisLocation: 'yAxisLocation',
//             }],
//           },
//         },
//         sectionId: 'sectionId',
//         style: {
//           height: 'height',
//           padding: {
//             bottom: 'bottom',
//             left: 'left',
//             right: 'right',
//             top: 'top',
//           },
//         },
//       }],
//       headerSections: [{
//         layout: {
//           freeFormLayout: {
//             elements: [{
//               backgroundStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               borderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               elementId: 'elementId',
//               elementType: 'elementType',
//               height: 'height',
//               loadingAnimation: {
//                 visibility: 'visibility',
//               },
//               renderingRules: [{
//                 configurationOverrides: {
//                   visibility: 'visibility',
//                 },
//                 expression: 'expression',
//               }],
//               selectedBorderStyle: {
//                 color: 'color',
//                 visibility: 'visibility',
//               },
//               visibility: 'visibility',
//               width: 'width',
//               xAxisLocation: 'xAxisLocation',
//               yAxisLocation: 'yAxisLocation',
//             }],
//           },
//         },
//         sectionId: 'sectionId',
//         style: {
//           height: 'height',
//           padding: {
//             bottom: 'bottom',
//             left: 'left',
//             right: 'right',
//             top: 'top',
//           },
//         },
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layoutconfiguration.html
//
type CfnTemplatePropsMixin_LayoutConfigurationProperty struct {
	// A free-form is optimized for a fixed width and has more control over the exact placement of layout elements.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layoutconfiguration.html#cfn-quicksight-template-layoutconfiguration-freeformlayout
	//
	FreeFormLayout interface{} `field:"optional" json:"freeFormLayout" yaml:"freeFormLayout"`
	// A type of layout that can be used on a sheet.
	//
	// In a grid layout, visuals snap to a grid with standard spacing and alignment. Dashboards are displayed as designed, with options to fit to screen or view at actual size. A grid layout can be configured to behave in one of two ways when the viewport is resized: `FIXED` or `RESPONSIVE` .
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layoutconfiguration.html#cfn-quicksight-template-layoutconfiguration-gridlayout
	//
	GridLayout interface{} `field:"optional" json:"gridLayout" yaml:"gridLayout"`
	// A section based layout organizes visuals into multiple sections and has customized header, footer and page break.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-layoutconfiguration.html#cfn-quicksight-template-layoutconfiguration-sectionbasedlayout
	//
	SectionBasedLayout interface{} `field:"optional" json:"sectionBasedLayout" yaml:"sectionBasedLayout"`
}

