package awsapiportal


// Represents custom colors for a published portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   customColorsProperty := &CustomColorsProperty{
//   	AccentColor: jsii.String("accentColor"),
//   	BackgroundColor: jsii.String("backgroundColor"),
//   	ErrorValidationColor: jsii.String("errorValidationColor"),
//   	HeaderColor: jsii.String("headerColor"),
//   	NavigationColor: jsii.String("navigationColor"),
//   	TextColor: jsii.String("textColor"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html
//
type CfnPortalPropsMixin_CustomColorsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-accentcolor
	//
	AccentColor *string `field:"optional" json:"accentColor" yaml:"accentColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-backgroundcolor
	//
	BackgroundColor *string `field:"optional" json:"backgroundColor" yaml:"backgroundColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-errorvalidationcolor
	//
	ErrorValidationColor *string `field:"optional" json:"errorValidationColor" yaml:"errorValidationColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-headercolor
	//
	HeaderColor *string `field:"optional" json:"headerColor" yaml:"headerColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-navigationcolor
	//
	NavigationColor *string `field:"optional" json:"navigationColor" yaml:"navigationColor"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-customcolors.html#cfn-apiportal-portal-customcolors-textcolor
	//
	TextColor *string `field:"optional" json:"textColor" yaml:"textColor"`
}

