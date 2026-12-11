package interfacesawsfsx


// A reference to a SnapshotPolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   snapshotPolicyReference := &SnapshotPolicyReference{
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
type SnapshotPolicyReference struct {
	// The ResourceARN of the SnapshotPolicy resource.
	ResourceArn *string `field:"required" json:"resourceArn" yaml:"resourceArn"`
}

