package awsopensearchservice


// Properties for CfnReplicationPeerPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnReplicationPeerMixinProps := &CfnReplicationPeerMixinProps{
//   	DomainName: jsii.String("domainName"),
//   	PeerDomainArn: jsii.String("peerDomainArn"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchservice-replicationpeer.html
//
type CfnReplicationPeerMixinProps struct {
	// The name of the domain to replicate, which becomes the primary.
	//
	// The domain must be in the same account and Region as the stack. After a switchover or failover this domain may no longer be the primary.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchservice-replicationpeer.html#cfn-opensearchservice-replicationpeer-domainname
	//
	DomainName *string `field:"optional" json:"domainName" yaml:"domainName"`
	// The ARN of the domain to replicate with, which becomes the secondary.
	//
	// The peer domain must be in the same account and can be in the same or another Region.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-opensearchservice-replicationpeer.html#cfn-opensearchservice-replicationpeer-peerdomainarn
	//
	PeerDomainArn *string `field:"optional" json:"peerDomainArn" yaml:"peerDomainArn"`
}

