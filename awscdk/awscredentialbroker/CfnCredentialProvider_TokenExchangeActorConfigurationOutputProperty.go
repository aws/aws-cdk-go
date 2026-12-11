package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   tokenExchangeActorConfigurationOutputProperty := &TokenExchangeActorConfigurationOutputProperty{
//   	ActorTokenContent: jsii.String("actorTokenContent"),
//
//   	// the properties below are optional
//   	ActorTokenScopes: &[]*string{
//   		jsii.String("actorTokenScopes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationoutput.html
//
type CfnCredentialProvider_TokenExchangeActorConfigurationOutputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-tokenexchangeactorconfigurationoutput-actortokencontent
	//
	ActorTokenContent *string `field:"required" json:"actorTokenContent" yaml:"actorTokenContent"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationoutput.html#cfn-credentialbroker-credentialprovider-tokenexchangeactorconfigurationoutput-actortokenscopes
	//
	ActorTokenScopes *[]*string `field:"optional" json:"actorTokenScopes" yaml:"actorTokenScopes"`
}

