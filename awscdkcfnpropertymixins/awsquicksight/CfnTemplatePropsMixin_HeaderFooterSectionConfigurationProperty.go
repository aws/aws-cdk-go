package awsquicksight


// The configuration of a header or footer section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const headerFooterSectionConfigurationProperty: quicksight.CfnTemplatePropsMixin.HeaderFooterSectionConfigurationProperty = {
//     layout: {
//       freeFormLayout: {
//         elements: [{
//           backgroundStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           borderStyle: {
//             color: 'color',
//             visibility: 'visibility',
//           },
//           elementId: 'elementId',
//           elementType: 'elementType',
//           height: 'height',
//           loadingAnimation: {
//             visibility: 'visibility',
//           },
//           renderingRules: [{
//             configurationOverrides: {
//               visibility: 'visibility',
//             },
//             expression: 'expression',
//           }],
//           selectedBorderStyle: {
//             color: 'color',
//             visibility: 'visibility',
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-headerfootersectionconfiguration.html
//
type CfnTemplatePropsMixin_HeaderFooterSectionConfigurationProperty struct {
	// The layout configuration of the header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-headerfootersectionconfiguration.html#cfn-quicksight-template-headerfootersectionconfiguration-layout
	//
	Layout interface{} `field:"optional" json:"layout" yaml:"layout"`
	// The unique identifier of the header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-headerfootersectionconfiguration.html#cfn-quicksight-template-headerfootersectionconfiguration-sectionid
	//
	SectionId *string `field:"optional" json:"sectionId" yaml:"sectionId"`
	// The style options of a header or footer section.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-headerfootersectionconfiguration.html#cfn-quicksight-template-headerfootersectionconfiguration-style
	//
	Style interface{} `field:"optional" json:"style" yaml:"style"`
}

