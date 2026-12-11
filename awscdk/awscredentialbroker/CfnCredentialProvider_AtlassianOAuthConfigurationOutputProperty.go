package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   atlassianOAuthConfigurationOutputProperty := &AtlassianOAuthConfigurationOutputProperty{
//   	ClientAuthenticationConfiguration: &ClientAuthenticationConfigurationOutputProperty{
//   		ClientAuthenticationMethod: jsii.String("clientAuthenticationMethod"),
//   		ClientId: jsii.String("clientId"),
//   		ClientSecretArn: jsii.String("clientSecretArn"),
//   		ClientSecretJsonKey: jsii.String("clientSecretJsonKey"),
//   		ClientSecretSource: jsii.String("clientSecretSource"),
//   	},
//   	OauthDiscovery: &OAuthDiscoveryProperty{
//   		AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   			Issuer: jsii.String("issuer"),
//   			TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   			// the properties below are optional
//   			AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   		},
//   		DiscoveryUrl: jsii.String("discoveryUrl"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-atlassianoauthconfigurationoutput.html
//
type CfnCredentialProvider_AtlassianOAuthConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-atlassianoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-atlassianoauthconfigurationoutput-clientauthenticationconfiguration
	//
	ClientAuthenticationConfiguration interface{} `field:"optional" json:"clientAuthenticationConfiguration" yaml:"clientAuthenticationConfiguration"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-atlassianoauthconfigurationoutput.html#cfn-credentialbroker-credentialprovider-atlassianoauthconfigurationoutput-oauthdiscovery
	//
	OauthDiscovery interface{} `field:"optional" json:"oauthDiscovery" yaml:"oauthDiscovery"`
}

