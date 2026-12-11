package interfacesawsopensearchservice


// A reference to a ReplicationPeer resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   replicationPeerReference := &ReplicationPeerReference{
//   	DomainName: jsii.String("domainName"),
//   	PeerDomainArn: jsii.String("peerDomainArn"),
//   }
//
type ReplicationPeerReference struct {
	// The DomainName of the ReplicationPeer resource.
	DomainName *string `field:"required" json:"domainName" yaml:"domainName"`
	// The PeerDomainArn of the ReplicationPeer resource.
	PeerDomainArn *string `field:"required" json:"peerDomainArn" yaml:"peerDomainArn"`
}

