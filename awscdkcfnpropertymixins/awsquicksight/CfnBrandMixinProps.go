package awsquicksight

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnBrandPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const cfnBrandMixinProps: quicksight.CfnBrandMixinProps = {
//     brandDefinition: {
//       applicationTheme: {
//         brandColorPalette: {
//           accent: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           danger: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           dimension: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           info: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           measure: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           primary: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           secondary: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           success: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//           warning: {
//             background: 'background',
//             foreground: 'foreground',
//           },
//         },
//         brandElementStyle: {
//           navbarStyle: {
//             contextualNavbar: {
//               background: 'background',
//               foreground: 'foreground',
//             },
//             globalNavbar: {
//               background: 'background',
//               foreground: 'foreground',
//             },
//           },
//         },
//       },
//       brandName: 'brandName',
//       description: 'description',
//     },
//     brandId: 'brandId',
//     tags: [{
//       key: 'key',
//       value: 'value',
//     }],
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-brand.html
//
type CfnBrandMixinProps struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-brand.html#cfn-quicksight-brand-branddefinition
	//
	BrandDefinition interface{} `field:"optional" json:"brandDefinition" yaml:"brandDefinition"`
	// The ID of the QuickSight brand.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-brand.html#cfn-quicksight-brand-brandid
	//
	BrandId *string `field:"optional" json:"brandId" yaml:"brandId"`
	// The tags for the brand.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-quicksight-brand.html#cfn-quicksight-brand-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

