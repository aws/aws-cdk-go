package interfacesawsfsx


// A reference to a SnapmirrorPolicy resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   snapmirrorPolicyReference := &SnapmirrorPolicyReference{
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
type SnapmirrorPolicyReference struct {
	// The ResourceARN of the SnapmirrorPolicy resource.
	ResourceArn *string `field:"required" json:"resourceArn" yaml:"resourceArn"`
}

