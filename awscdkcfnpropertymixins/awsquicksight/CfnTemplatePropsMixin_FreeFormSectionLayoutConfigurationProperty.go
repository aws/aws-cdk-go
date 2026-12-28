package awsquicksight


// The free-form layout configuration of a section.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const freeFormSectionLayoutConfigurationProperty: quicksight.CfnTemplatePropsMixin.FreeFormSectionLayoutConfigurationProperty = {
//     elements: [{
//       backgroundStyle: {
//         color: 'color',
//         visibility: 'visibility',
//       },
//       borderStyle: {
//         color: 'color',
//         visibility: 'visibility',
//       },
//       elementId: 'elementId',
//       elementType: 'elementType',
//       height: 'height',
//       loadingAnimation: {
//         visibility: 'visibility',
//       },
//       renderingRules: [{
//         configurationOverrides: {
//           visibility: 'visibility',
//         },
//         expression: 'expression',
//       }],
//       selectedBorderStyle: {
//         color: 'color',
//         visibility: 'visibility',
//       },
//       visibility: 'visibility',
//       width: 'width',
//       xAxisLocation: 'xAxisLocation',
//       yAxisLocation: 'yAxisLocation',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-freeformsectionlayoutconfiguration.html
//
type CfnTemplatePropsMixin_FreeFormSectionLayoutConfigurationProperty struct {
	// The elements that are included in the free-form layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-freeformsectionlayoutconfiguration.html#cfn-quicksight-template-freeformsectionlayoutconfiguration-elements
	//
	Elements interface{} `field:"optional" json:"elements" yaml:"elements"`
}

