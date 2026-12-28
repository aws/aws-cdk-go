package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const staticFileUrlSourceOptionsProperty: quicksight.CfnTemplatePropsMixin.StaticFileUrlSourceOptionsProperty = {
//     url: 'url',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfileurlsourceoptions.html
//
type CfnTemplatePropsMixin_StaticFileUrlSourceOptionsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-template-staticfileurlsourceoptions.html#cfn-quicksight-template-staticfileurlsourceoptions-url
	//
	Url *string `field:"optional" json:"url" yaml:"url"`
}

