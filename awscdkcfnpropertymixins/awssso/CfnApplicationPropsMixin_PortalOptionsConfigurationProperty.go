package awssso


// A structure that describes the options for the portal associated with an application.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sso as sso } from '@aws-cdk/cfn-property-mixins';
//   const portalOptionsConfigurationProperty: sso.CfnApplicationPropsMixin.PortalOptionsConfigurationProperty = {
//     signInOptions: {
//       applicationUrl: 'applicationUrl',
//       origin: 'origin',
//     },
//     visibility: 'visibility',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-application-portaloptionsconfiguration.html
//
type CfnApplicationPropsMixin_PortalOptionsConfigurationProperty struct {
	// A structure that describes the sign-in options for the access portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-application-portaloptionsconfiguration.html#cfn-sso-application-portaloptionsconfiguration-signinoptions
	//
	SignInOptions interface{} `field:"optional" json:"signInOptions" yaml:"signInOptions"`
	// Indicates whether this application is visible in the access portal.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sso-application-portaloptionsconfiguration.html#cfn-sso-application-portaloptionsconfiguration-visibility
	//
	Visibility *string `field:"optional" json:"visibility" yaml:"visibility"`
}

