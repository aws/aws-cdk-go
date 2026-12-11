package awscredentialbroker


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   customerManagedEncryptionProperty := &CustomerManagedEncryptionProperty{
//   	KmsKeyIdentifier: jsii.String("kmsKeyIdentifier"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-customermanagedencryption.html
//
type CfnCredentialProvider_CustomerManagedEncryptionProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialprovider-customermanagedencryption.html#cfn-credentialbroker-credentialprovider-customermanagedencryption-kmskeyidentifier
	//
	KmsKeyIdentifier *string `field:"required" json:"kmsKeyIdentifier" yaml:"kmsKeyIdentifier"`
}

