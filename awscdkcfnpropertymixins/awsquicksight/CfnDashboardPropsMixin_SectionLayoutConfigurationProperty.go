package awsquicksight


// The layout configuration of a section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sectionLayoutConfigurationProperty: quicksight.CfnDashboardPropsMixin.SectionLayoutConfigurationProperty = {
//     freeFormLayout: {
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
//         elementId: 'elementId',
//         elementType: 'elementType',
//         height: 'height',
//         loadingAnimation: {
//           visibility: 'visibility',
//         },
//         padding: 'padding',
//         renderingRules: [{
//           configurationOverrides: {
//             visibility: 'visibility',
//           },
//           expression: 'expression',
//         }],
//         selectedBorderStyle: {
//           color: 'color',
//           visibility: 'visibility',
//           width: 'width',
//         },
//         visibility: 'visibility',
//         width: 'width',
//         xAxisLocation: 'xAxisLocation',
//         yAxisLocation: 'yAxisLocation',
//       }],
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionlayoutconfiguration.html
//
type CfnDashboardPropsMixin_SectionLayoutConfigurationProperty struct {
	// The free-form layout configuration of a section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-sectionlayoutconfiguration.html#cfn-quicksight-dashboard-sectionlayoutconfiguration-freeformlayout
	//
	FreeFormLayout interface{} `field:"optional" json:"freeFormLayout" yaml:"freeFormLayout"`
}

