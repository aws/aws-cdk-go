package awsappintegrations


// The authentication settings that Connect Customer uses to call an external application endpoint.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   authConfigProperty := &AuthConfigProperty{
//   	AuthType: jsii.String("authType"),
//
//   	// the properties below are optional
//   	AudienceOverride: jsii.String("audienceOverride"),
//   	CredentialProviderIdentifier: jsii.String("credentialProviderIdentifier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-authconfig.html
//
type CfnApplication_AuthConfigProperty struct {
	// The type of authentication that Connect Customer uses to call the external application endpoint.
	//
	// Required for A2A_SERVER applications. API_KEY uses the AWS Secrets Manager secret in CredentialProviderIdentifier. CONNECT_JWT issues a short-lived, signed JSON Web Token (JWT) and doesn't need a stored credential.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-authconfig.html#cfn-appintegrations-application-authconfig-authtype
	//
	AuthType *string `field:"required" json:"authType" yaml:"authType"`
	// The value that Connect Customer uses as the audience (aud) claim of the JSON Web Token (JWT) that it issues.
	//
	// You can specify it only when AuthType is CONNECT_JWT. If you don't specify it, the audience is the AccessUrl of the application. The value can't contain connect.amazonaws.com.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-authconfig.html#cfn-appintegrations-application-authconfig-audienceoverride
	//
	AudienceOverride *string `field:"optional" json:"audienceOverride" yaml:"audienceOverride"`
	// The ARN of the AWS Secrets Manager secret that stores the credentials.
	//
	// The secret must be accessible to Connect Customer. Required when AuthType is API_KEY. Don't specify it when AuthType is CONNECT_JWT.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-appintegrations-application-authconfig.html#cfn-appintegrations-application-authconfig-credentialprovideridentifier
	//
	CredentialProviderIdentifier *string `field:"optional" json:"credentialProviderIdentifier" yaml:"credentialProviderIdentifier"`
}

