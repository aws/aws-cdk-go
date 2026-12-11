package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnStorageVirtualMachinePeer`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnStorageVirtualMachinePeerProps := &CfnStorageVirtualMachinePeerProps{
//   	Applications: &[]*string{
//   		jsii.String("applications"),
//   	},
//   	PeerSvmName: jsii.String("peerSvmName"),
//   	StorageVirtualMachineId: jsii.String("storageVirtualMachineId"),
//
//   	// the properties below are optional
//   	PeerClusterName: jsii.String("peerClusterName"),
//   	PeerSvmAlias: jsii.String("peerSvmAlias"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html
//
type CfnStorageVirtualMachinePeerProps struct {
	// The applications that can use the peer relationship, at least one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-applications
	//
	Applications *[]*string `field:"required" json:"applications" yaml:"applications"`
	// The name of the SVM to peer with, as it is known in ONTAP on the peer cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-peersvmname
	//
	PeerSvmName *string `field:"required" json:"peerSvmName" yaml:"peerSvmName"`
	// The ID of the local storage virtual machine (SVM) that initiates the peer relationship.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-storagevirtualmachineid
	//
	StorageVirtualMachineId *string `field:"required" json:"storageVirtualMachineId" yaml:"storageVirtualMachineId"`
	// The ONTAP name of the peer cluster.
	//
	// Omit to peer with an SVM on the same file system. A cross-cluster peer requires a cluster peer with that cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-peerclustername
	//
	PeerClusterName *string `field:"optional" json:"peerClusterName" yaml:"peerClusterName"`
	// A local alias for the peer SVM.
	//
	// Use an alias when the peer SVM has the same name as a local SVM. After it is set, it can be changed but not removed; removing it from the template leaves the current alias.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-peersvmalias
	//
	PeerSvmAlias *string `field:"optional" json:"peerSvmAlias" yaml:"peerSvmAlias"`
	// A list of tags to apply to the SVM peer relationship, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

