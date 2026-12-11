package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnClusterPeerPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnClusterPeerMixinProps := &CfnClusterPeerMixinProps{
//   	AllowedSvmIds: &[]*string{
//   		jsii.String("allowedSvmIds"),
//   	},
//   	AllowedSvmMode: jsii.String("allowedSvmMode"),
//   	FileSystemId: jsii.String("fileSystemId"),
//   	PassphraseSecretArn: jsii.String("passphraseSecretArn"),
//   	PeerAddresses: &[]*string{
//   		jsii.String("peerAddresses"),
//   	},
//   	PeerClusterName: jsii.String("peerClusterName"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html
//
type CfnClusterPeerMixinProps struct {
	// The local SVMs the peer cluster may peer with automatically, when AllowedSvmMode is SPECIFIED.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-allowedsvmids
	//
	AllowedSvmIds *[]*string `field:"optional" json:"allowedSvmIds" yaml:"allowedSvmIds"`
	// Which local SVMs the peer cluster may peer with automatically: ALL, NONE, or SPECIFIED (the SVMs in AllowedSvmIds).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-allowedsvmmode
	//
	AllowedSvmMode *string `field:"optional" json:"allowedSvmMode" yaml:"allowedSvmMode"`
	// The ID of the local file system.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-filesystemid
	//
	FileSystemId *string `field:"optional" json:"fileSystemId" yaml:"fileSystemId"`
	// The ARN of an AWS Secrets Manager secret whose plain-text value is the cluster peering passphrase.
	//
	// Required when you create the cluster peer. Both sides of the relationship must use the same passphrase. The secret must allow FSx to read it.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-passphrasesecretarn
	//
	PassphraseSecretArn *string `field:"optional" json:"passphraseSecretArn" yaml:"passphraseSecretArn"`
	// The intercluster IP addresses of the peer cluster, at least one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-peeraddresses
	//
	PeerAddresses *[]*string `field:"optional" json:"peerAddresses" yaml:"peerAddresses"`
	// The ONTAP name of the peer cluster.
	//
	// After it is set, it can be changed but not removed; removing it from the template leaves the current name.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-peerclustername
	//
	PeerClusterName *string `field:"optional" json:"peerClusterName" yaml:"peerClusterName"`
	// A list of tags to apply to the cluster peer relationship, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-clusterpeer.html#cfn-fsx-clusterpeer-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

