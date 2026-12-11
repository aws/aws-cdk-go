package interfacesawsfsx


// A reference to a ClusterPeer resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   clusterPeerReference := &ClusterPeerReference{
//   	ResourceArn: jsii.String("resourceArn"),
//   }
//
type ClusterPeerReference struct {
	// The ResourceARN of the ClusterPeer resource.
	ResourceArn *string `field:"required" json:"resourceArn" yaml:"resourceArn"`
}

