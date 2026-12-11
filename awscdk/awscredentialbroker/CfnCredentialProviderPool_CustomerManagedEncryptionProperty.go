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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-customermanagedencryption.html
//
type CfnCredentialProviderPool_CustomerManagedEncryptionProperty struct {
	// The ARN of the customer managed AWS KMS key.
	//
	// A key ID, alias name or alias ARN is not accepted.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-credentialbroker-credentialproviderpool-customermanagedencryption.html#cfn-credentialbroker-credentialproviderpool-customermanagedencryption-kmskeyidentifier
	//
	KmsKeyIdentifier *string `field:"required" json:"kmsKeyIdentifier" yaml:"kmsKeyIdentifier"`
}

