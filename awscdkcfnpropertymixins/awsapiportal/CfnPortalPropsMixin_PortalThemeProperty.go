package awsapiportal


// Defines the theme for a portal.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   portalThemeProperty := &PortalThemeProperty{
//   	CustomColors: &CustomColorsProperty{
//   		AccentColor: jsii.String("accentColor"),
//   		BackgroundColor: jsii.String("backgroundColor"),
//   		ErrorValidationColor: jsii.String("errorValidationColor"),
//   		HeaderColor: jsii.String("headerColor"),
//   		NavigationColor: jsii.String("navigationColor"),
//   		TextColor: jsii.String("textColor"),
//   	},
//   	LogoUploadedAt: jsii.String("logoUploadedAt"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portaltheme.html
//
type CfnPortalPropsMixin_PortalThemeProperty struct {
	// Represents custom colors for a published portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portaltheme.html#cfn-apiportal-portal-portaltheme-customcolors
	//
	CustomColors interface{} `field:"optional" json:"customColors" yaml:"customColors"`
	// The timestamp when the logo was last uploaded.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portaltheme.html#cfn-apiportal-portal-portaltheme-logouploadedat
	//
	LogoUploadedAt *string `field:"optional" json:"logoUploadedAt" yaml:"logoUploadedAt"`
}

