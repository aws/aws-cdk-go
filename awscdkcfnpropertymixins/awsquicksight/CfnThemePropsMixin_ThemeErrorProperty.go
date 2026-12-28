package awsquicksight


// Theme error.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const themeErrorProperty: quicksight.CfnThemePropsMixin.ThemeErrorProperty = {
//     message: 'message',
//     type: 'type',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeerror.html
//
type CfnThemePropsMixin_ThemeErrorProperty struct {
	// The error message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeerror.html#cfn-quicksight-theme-themeerror-message
	//
	Message *string `field:"optional" json:"message" yaml:"message"`
	// The type of error.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-themeerror.html#cfn-quicksight-theme-themeerror-type
	//
	Type *string `field:"optional" json:"type" yaml:"type"`
}

