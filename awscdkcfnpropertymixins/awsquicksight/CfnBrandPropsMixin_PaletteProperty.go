package awsquicksight


// The palette colors.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const paletteProperty: quicksight.CfnBrandPropsMixin.PaletteProperty = {
//     background: 'background',
//     foreground: 'foreground',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-palette.html
//
type CfnBrandPropsMixin_PaletteProperty struct {
	// The background color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-palette.html#cfn-quicksight-brand-palette-background
	//
	Background *string `field:"optional" json:"background" yaml:"background"`
	// The foreground color.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-palette.html#cfn-quicksight-brand-palette-foreground
	//
	Foreground *string `field:"optional" json:"foreground" yaml:"foreground"`
}

