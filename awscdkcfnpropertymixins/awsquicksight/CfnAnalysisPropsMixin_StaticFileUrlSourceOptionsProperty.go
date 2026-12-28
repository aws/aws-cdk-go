package awsquicksight


// The structure that contains the URL to download the static file from.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const staticFileUrlSourceOptionsProperty: quicksight.CfnAnalysisPropsMixin.StaticFileUrlSourceOptionsProperty = {
//     url: 'url',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-staticfileurlsourceoptions.html
//
type CfnAnalysisPropsMixin_StaticFileUrlSourceOptionsProperty struct {
	// The URL to download the static file from.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-analysis-staticfileurlsourceoptions.html#cfn-quicksight-analysis-staticfileurlsourceoptions-url
	//
	Url *string `field:"optional" json:"url" yaml:"url"`
}

