package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const fontWeightProperty: quicksight.CfnThemePropsMixin.FontWeightProperty = {
//     name: 'name',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-fontweight.html
//
type CfnThemePropsMixin_FontWeightProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-fontweight.html#cfn-quicksight-theme-fontweight-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
}

