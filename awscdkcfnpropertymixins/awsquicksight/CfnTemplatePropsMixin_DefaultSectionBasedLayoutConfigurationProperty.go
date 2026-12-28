package awsquicksight


// The options that determine the default settings for a section-based layout configuration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const defaultSectionBasedLayoutConfigurationProperty: quicksight.CfnTemplatePropsMixin.DefaultSectionBasedLayoutConfigurationProperty = {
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
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-defaultsectionbasedlayoutconfiguration.html
//
type CfnTemplatePropsMixin_DefaultSectionBasedLayoutConfigurationProperty struct {
	// Determines the screen canvas size options for a section-based layout.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-defaultsectionbasedlayoutconfiguration.html#cfn-quicksight-template-defaultsectionbasedlayoutconfiguration-canvassizeoptions
	//
	CanvasSizeOptions interface{} `field:"optional" json:"canvasSizeOptions" yaml:"canvasSizeOptions"`
}

