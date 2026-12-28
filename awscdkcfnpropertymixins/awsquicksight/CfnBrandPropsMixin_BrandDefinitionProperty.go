package awsquicksight


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const brandDefinitionProperty: quicksight.CfnBrandPropsMixin.BrandDefinitionProperty = {
//     applicationTheme: {
//       brandColorPalette: {
//         accent: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         danger: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         dimension: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         info: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         measure: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         primary: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         secondary: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         success: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//         warning: {
//           background: 'background',
//           foreground: 'foreground',
//         },
//       },
//       brandElementStyle: {
//         navbarStyle: {
//           contextualNavbar: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           globalNavbar: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//         },
//       },
//     },
//     brandName: 'brandName',
//     description: 'description',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-branddefinition.html
//
type CfnBrandPropsMixin_BrandDefinitionProperty struct {
	// The application theme.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-branddefinition.html#cfn-quicksight-brand-branddefinition-applicationtheme
	//
	ApplicationTheme interface{} `field:"optional" json:"applicationTheme" yaml:"applicationTheme"`
	// The name of the brand.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-branddefinition.html#cfn-quicksight-brand-branddefinition-brandname
	//
	BrandName *string `field:"optional" json:"brandName" yaml:"brandName"`
	// The description of the brand.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-branddefinition.html#cfn-quicksight-brand-branddefinition-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
}

