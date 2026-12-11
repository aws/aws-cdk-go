package awsapiportal


// Contains the content that is visible to portal consumers including the themes, display names, and description.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   portalContentProperty := &PortalContentProperty{
//   	DisplayName: jsii.String("displayName"),
//   	Theme: &PortalThemeProperty{
//   		CustomColors: &CustomColorsProperty{
//   			AccentColor: jsii.String("accentColor"),
//   			BackgroundColor: jsii.String("backgroundColor"),
//   			ErrorValidationColor: jsii.String("errorValidationColor"),
//   			HeaderColor: jsii.String("headerColor"),
//   			NavigationColor: jsii.String("navigationColor"),
//   			TextColor: jsii.String("textColor"),
//   		},
//
//   		// the properties below are optional
//   		LogoUploadedAt: jsii.String("logoUploadedAt"),
//   	},
//
//   	// the properties below are optional
//   	Description: jsii.String("description"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portalcontent.html
//
type CfnPortal_PortalContentProperty struct {
	// The display name for the portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portalcontent.html#cfn-apiportal-portal-portalcontent-displayname
	//
	DisplayName *string `field:"required" json:"displayName" yaml:"displayName"`
	// Defines the theme for a portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portalcontent.html#cfn-apiportal-portal-portalcontent-theme
	//
	Theme interface{} `field:"required" json:"theme" yaml:"theme"`
	// A description of the portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-apiportal-portal-portalcontent.html#cfn-apiportal-portal-portalcontent-description
	//
	Description *string `field:"optional" json:"description" yaml:"description"`
}

