package interfacesawsapiportal


// A reference to a ManagedApi resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   managedApiReference := &ManagedApiReference{
//   	ManagedApiArn: jsii.String("managedApiArn"),
//   }
//
type ManagedApiReference struct {
	// The ManagedApiArn of the ManagedApi resource.
	ManagedApiArn *string `field:"required" json:"managedApiArn" yaml:"managedApiArn"`
}

