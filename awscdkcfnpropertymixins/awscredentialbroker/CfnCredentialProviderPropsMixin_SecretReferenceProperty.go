package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   secretReferenceProperty := &SecretReferenceProperty{
//   	JsonKey: jsii.String("jsonKey"),
//   	SecretId: jsii.String("secretId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-secretreference.html
//
type CfnCredentialProviderPropsMixin_SecretReferenceProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-secretreference.html#cfn-credentialbroker-credentialprovider-secretreference-jsonkey
	//
	JsonKey *string `field:"optional" json:"jsonKey" yaml:"jsonKey"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-secretreference.html#cfn-credentialbroker-credentialprovider-secretreference-secretid
	//
	SecretId *string `field:"optional" json:"secretId" yaml:"secretId"`
}

