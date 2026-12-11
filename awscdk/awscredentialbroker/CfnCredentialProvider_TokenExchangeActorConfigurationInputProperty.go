package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   tokenExchangeActorConfigurationInputProperty := &TokenExchangeActorConfigurationInputProperty{
//   	ActorTokenContent: jsii.String("actorTokenContent"),
//
//   	// the properties below are optional
//   	ActorTokenScopes: &[]*string{
//   		jsii.String("actorTokenScopes"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationinput.html
//
type CfnCredentialProvider_TokenExchangeActorConfigurationInputProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationinput.html#cfn-credentialbroker-credentialprovider-tokenexchangeactorconfigurationinput-actortokencontent
	//
	ActorTokenContent *string `field:"required" json:"actorTokenContent" yaml:"actorTokenContent"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-tokenexchangeactorconfigurationinput.html#cfn-credentialbroker-credentialprovider-tokenexchangeactorconfigurationinput-actortokenscopes
	//
	ActorTokenScopes *[]*string `field:"optional" json:"actorTokenScopes" yaml:"actorTokenScopes"`
}

