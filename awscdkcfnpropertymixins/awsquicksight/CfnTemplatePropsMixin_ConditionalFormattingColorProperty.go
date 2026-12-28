package awsquicksight


// The formatting configuration for the color.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const conditionalFormattingColorProperty: quicksight.CfnTemplatePropsMixin.ConditionalFormattingColorProperty = {
//     gradient: {
//       color: {
//         stops: [{
//           color: 'color',
//           dataValue: 123,
//           gradientOffset: 123,
//         }],
//       },
//       expression: 'expression',
//     },
//     solid: {
//       color: 'color',
//       expression: 'expression',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingcolor.html
//
type CfnTemplatePropsMixin_ConditionalFormattingColorProperty struct {
	// Formatting configuration for gradient color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingcolor.html#cfn-quicksight-template-conditionalformattingcolor-gradient
	//
	Gradient interface{} `field:"optional" json:"gradient" yaml:"gradient"`
	// Formatting configuration for solid color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-conditionalformattingcolor.html#cfn-quicksight-template-conditionalformattingcolor-solid
	//
	Solid interface{} `field:"optional" json:"solid" yaml:"solid"`
}

