package awsquicksight


// The application theme.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const applicationThemeProperty: quicksight.CfnBrandPropsMixin.ApplicationThemeProperty = {
//     brandColorPalette: {
//       accent: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       danger: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       dimension: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       info: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       measure: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       primary: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       secondary: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       success: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       warning: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//     },
//     brandElementStyle: {
//       navbarStyle: {
//         contextualNavbar: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         globalNavbar: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-applicationtheme.html
//
type CfnBrandPropsMixin_ApplicationThemeProperty struct {
	// The color palette.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-applicationtheme.html#cfn-quicksight-brand-applicationtheme-brandcolorpalette
	//
	BrandColorPalette interface{} `field:"optional" json:"brandColorPalette" yaml:"brandColorPalette"`
	// The element style.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-applicationtheme.html#cfn-quicksight-brand-applicationtheme-brandelementstyle
	//
	BrandElementStyle interface{} `field:"optional" json:"brandElementStyle" yaml:"brandElementStyle"`
}

