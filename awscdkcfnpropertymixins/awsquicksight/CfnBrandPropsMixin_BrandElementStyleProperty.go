package awsquicksight


// The element style.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_quicksight as quicksight } from '@aws-cdk/cfn-property-mixins';
//   const brandElementStyleProperty: quicksight.CfnBrandPropsMixin.BrandElementStyleProperty = {
//     navbarStyle: {
//       contextualNavbar: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//       globalNavbar: {
//         background: 'background',
//         foreground: 'foreground',
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandelementstyle.html
//
type CfnBrandPropsMixin_BrandElementStyleProperty struct {
	// The navigation bar style.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-quicksight-brand-brandelementstyle.html#cfn-quicksight-brand-brandelementstyle-navbarstyle
	//
	NavbarStyle interface{} `field:"optional" json:"navbarStyle" yaml:"navbarStyle"`
}

