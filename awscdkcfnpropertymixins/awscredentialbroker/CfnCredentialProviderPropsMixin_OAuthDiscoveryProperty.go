package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   oAuthDiscoveryProperty := &OAuthDiscoveryProperty{
//   	AuthorizationServerMetadata: &AuthorizationServerMetadataProperty{
//   		AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   		Issuer: jsii.String("issuer"),
//   		TokenEndpoint: jsii.String("tokenEndpoint"),
//   	},
//   	DiscoveryUrl: jsii.String("discoveryUrl"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthdiscovery.html
//
type CfnCredentialProviderPropsMixin_OAuthDiscoveryProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthdiscovery.html#cfn-credentialbroker-credentialprovider-oauthdiscovery-authorizationservermetadata
	//
	AuthorizationServerMetadata interface{} `field:"optional" json:"authorizationServerMetadata" yaml:"authorizationServerMetadata"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-oauthdiscovery.html#cfn-credentialbroker-credentialprovider-oauthdiscovery-discoveryurl
	//
	DiscoveryUrl *string `field:"optional" json:"discoveryUrl" yaml:"discoveryUrl"`
}

