package interfacesawss3tables


// A reference to a StorageLens resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   storageLensReference := &StorageLensReference{
//   	StorageLensArn: jsii.String("storageLensArn"),
//   }
//
type StorageLensReference struct {
	// The StorageLensArn of the StorageLens resource.
	StorageLensArn *string `field:"required" json:"storageLensArn" yaml:"storageLensArn"`
}

