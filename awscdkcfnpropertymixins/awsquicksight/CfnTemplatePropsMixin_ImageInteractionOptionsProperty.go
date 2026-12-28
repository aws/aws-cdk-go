package awsquicksight


// The general image interactions setup for image publish options.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const imageInteractionOptionsProperty: quicksight.CfnTemplatePropsMixin.ImageInteractionOptionsProperty = {
//     imageMenuOption: {
//       availabilityStatus: 'availabilityStatus',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-imageinteractionoptions.html
//
type CfnTemplatePropsMixin_ImageInteractionOptionsProperty struct {
	// The menu options for the image.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-imageinteractionoptions.html#cfn-quicksight-template-imageinteractionoptions-imagemenuoption
	//
	ImageMenuOption interface{} `field:"optional" json:"imageMenuOption" yaml:"imageMenuOption"`
}

