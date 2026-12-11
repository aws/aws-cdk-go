package interfacesawscredentialbroker


// A reference to a CredentialProviderPool resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   credentialProviderPoolReference := &CredentialProviderPoolReference{
//   	CredentialProviderPoolArn: jsii.String("credentialProviderPoolArn"),
//   }
//
type CredentialProviderPoolReference struct {
	// The CredentialProviderPoolArn of the CredentialProviderPool resource.
	CredentialProviderPoolArn *string `field:"required" json:"credentialProviderPoolArn" yaml:"credentialProviderPoolArn"`
}

