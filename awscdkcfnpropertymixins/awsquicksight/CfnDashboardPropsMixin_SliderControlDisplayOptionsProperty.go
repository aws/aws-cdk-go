package awsquicksight


// The display options of a control.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sliderControlDisplayOptionsProperty: quicksight.CfnDashboardPropsMixin.SliderControlDisplayOptionsProperty = {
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-slidercontroldisplayoptions.html
//
type CfnDashboardPropsMixin_SliderControlDisplayOptionsProperty struct {
	// The configuration of info icon label options.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-slidercontroldisplayoptions.html#cfn-quicksight-dashboard-slidercontroldisplayoptions-infoiconlabeloptions
	//
	InfoIconLabelOptions interface{} `field:"optional" json:"infoIconLabelOptions" yaml:"infoIconLabelOptions"`
	// The options to configure the title visibility, name, and font size.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-dashboard-slidercontroldisplayoptions.html#cfn-quicksight-dashboard-slidercontroldisplayoptions-titleoptions
	//
	TitleOptions interface{} `field:"optional" json:"titleOptions" yaml:"titleOptions"`
}

