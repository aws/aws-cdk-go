package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   authorizationServerMetadataProperty := &AuthorizationServerMetadataProperty{
//   	Issuer: jsii.String("issuer"),
//   	TokenEndpoint: jsii.String("tokenEndpoint"),
//
//   	// the properties below are optional
//   	AuthorizationEndpoint: jsii.String("authorizationEndpoint"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-authorizationservermetadata.html
//
type CfnCredentialProvider_AuthorizationServerMetadataProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-authorizationservermetadata.html#cfn-credentialbroker-credentialprovider-authorizationservermetadata-issuer
	//
	Issuer *string `field:"required" json:"issuer" yaml:"issuer"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-authorizationservermetadata.html#cfn-credentialbroker-credentialprovider-authorizationservermetadata-tokenendpoint
	//
	TokenEndpoint *string `field:"required" json:"tokenEndpoint" yaml:"tokenEndpoint"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-authorizationservermetadata.html#cfn-credentialbroker-credentialprovider-authorizationservermetadata-authorizationendpoint
	//
	AuthorizationEndpoint *string `field:"optional" json:"authorizationEndpoint" yaml:"authorizationEndpoint"`
}

