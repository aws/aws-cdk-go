package awsquicksight


// The display options of a control.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sliderControlDisplayOptionsProperty: quicksight.CfnTemplatePropsMixin.SliderControlDisplayOptionsProperty = {
//     infoIconLabelOptions: {
//       infoIconText: 'infoIconText',
//       visibility: 'visibility',
//     },
//     titleOptions: {
//       customLabel: 'customLabel',
//       fontConfiguration: {
//         fontColor: 'fontColor',
//         fontDecoration: 'fontDecoration',
//         fontFamily: 'fontFamily',
//         fontSize: {
//           absolute: 'absolute',
//           relative: 'relative',
//         },
//         fontStyle: 'fontStyle',
//         fontWeight: {
//           name: 'name',
//         },
//       },
//       visibility: 'visibility',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-slidercontroldisplayoptions.html
//
type CfnTemplatePropsMixin_SliderControlDisplayOptionsProperty struct {
	// The configuration of info icon label options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-slidercontroldisplayoptions.html#cfn-quicksight-template-slidercontroldisplayoptions-infoiconlabeloptions
	//
	InfoIconLabelOptions interface{} `field:"optional" json:"infoIconLabelOptions" yaml:"infoIconLabelOptions"`
	// The options to configure the title visibility, name, and font size.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-slidercontroldisplayoptions.html#cfn-quicksight-template-slidercontroldisplayoptions-titleoptions
	//
	TitleOptions interface{} `field:"optional" json:"titleOptions" yaml:"titleOptions"`
}

