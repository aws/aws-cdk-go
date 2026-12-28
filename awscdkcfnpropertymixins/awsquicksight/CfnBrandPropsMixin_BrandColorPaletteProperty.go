package awsquicksight


// The color palette.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const brandColorPaletteProperty: quicksight.CfnBrandPropsMixin.BrandColorPaletteProperty = {
//     accent: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     danger: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     dimension: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     info: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     measure: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     primary: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     secondary: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     success: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//     warning: {
//       background: 'background',
//       foreground: 'foreground',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html
//
type CfnBrandPropsMixin_BrandColorPaletteProperty struct {
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-accent
	//
	Accent interface{} `field:"optional" json:"accent" yaml:"accent"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-danger
	//
	Danger interface{} `field:"optional" json:"danger" yaml:"danger"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-dimension
	//
	Dimension interface{} `field:"optional" json:"dimension" yaml:"dimension"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-info
	//
	Info interface{} `field:"optional" json:"info" yaml:"info"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-measure
	//
	Measure interface{} `field:"optional" json:"measure" yaml:"measure"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-primary
	//
	Primary interface{} `field:"optional" json:"primary" yaml:"primary"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-secondary
	//
	Secondary interface{} `field:"optional" json:"secondary" yaml:"secondary"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-success
	//
	Success interface{} `field:"optional" json:"success" yaml:"success"`
	// The palette colors.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandcolorpalette.html#cfn-quicksight-brand-brandcolorpalette-warning
	//
	Warning interface{} `field:"optional" json:"warning" yaml:"warning"`
}

