package awsquicksight


// The configuration of a header or footer section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const headerFooterSectionConfigurationProperty: quicksight.CfnDashboardPropsMixin.HeaderFooterSectionConfigurationProperty = {
//     layout: {
//       freeFormLayout: {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-headerfootersectionconfiguration.html
//
type CfnDashboardPropsMixin_HeaderFooterSectionConfigurationProperty struct {
	// The layout configuration of the header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-headerfootersectionconfiguration.html#cfn-quicksight-dashboard-headerfootersectionconfiguration-layout
	//
	Layout interface{} `field:"optional" json:"layout" yaml:"layout"`
	// The unique identifier of the header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-headerfootersectionconfiguration.html#cfn-quicksight-dashboard-headerfootersectionconfiguration-sectionid
	//
	SectionId *string `field:"optional" json:"sectionId" yaml:"sectionId"`
	// The style options of a header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-headerfootersectionconfiguration.html#cfn-quicksight-dashboard-headerfootersectionconfiguration-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
}

