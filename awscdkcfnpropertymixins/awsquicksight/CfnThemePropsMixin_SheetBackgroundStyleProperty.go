package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const sheetBackgroundStyleProperty: quicksight.CfnThemePropsMixin.SheetBackgroundStyleProperty = {
//     color: 'color',
//     gradient: 'gradient',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetbackgroundstyle.html
//
type CfnThemePropsMixin_SheetBackgroundStyleProperty struct {
	// String to encapsulate the most generic way Color can be formatted (words, hexStrings etc).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetbackgroundstyle.html#cfn-quicksight-theme-sheetbackgroundstyle-color
	//
	Color *string `field:"optional" json:"color" yaml:"color"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-theme-sheetbackgroundstyle.html#cfn-quicksight-theme-sheetbackgroundstyle-gradient
	//
	Gradient *string `field:"optional" json:"gradient" yaml:"gradient"`
}

