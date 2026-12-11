package interfacesawscredentialbroker


// A reference to a CredentialProvider resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   credentialProviderReference := &CredentialProviderReference{
//   	CredentialProviderArn: jsii.String("credentialProviderArn"),
//   }
//
type CredentialProviderReference struct {
	// The CredentialProviderArn of the CredentialProvider resource.
	CredentialProviderArn *string `field:"required" json:"credentialProviderArn" yaml:"credentialProviderArn"`
}

