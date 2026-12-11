package interfacesawsfsx


// A reference to a StorageVirtualMachinePeer resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   storageVirtualMachinePeerReference := &StorageVirtualMachinePeerReference{
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
type StorageVirtualMachinePeerReference struct {
	// The ResourceARN of the StorageVirtualMachinePeer resource.
	ResourceArn *string `field:"required" json:"resourceArn" yaml:"resourceArn"`
}

