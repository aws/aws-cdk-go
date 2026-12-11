package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnStorageVirtualMachinePeerPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnStorageVirtualMachinePeerMixinProps := &CfnStorageVirtualMachinePeerMixinProps{
//   	Applications: &[]*string{
//   		jsii.String("applications"),
//   	},
//   	PeerClusterName: jsii.String("peerClusterName"),
//   	PeerSvmAlias: jsii.String("peerSvmAlias"),
//   	PeerSvmName: jsii.String("peerSvmName"),
//   	StorageVirtualMachineId: jsii.String("storageVirtualMachineId"),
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
type CfnStorageVirtualMachinePeerMixinProps struct {
	// The applications that can use the peer relationship, at least one.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-applications
	//
	Applications *[]*string `field:"optional" json:"applications" yaml:"applications"`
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
	// The name of the SVM to peer with, as it is known in ONTAP on the peer cluster.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-peersvmname
	//
	PeerSvmName *string `field:"optional" json:"peerSvmName" yaml:"peerSvmName"`
	// The ID of the local storage virtual machine (SVM) that initiates the peer relationship.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-storagevirtualmachineid
	//
	StorageVirtualMachineId *string `field:"optional" json:"storageVirtualMachineId" yaml:"storageVirtualMachineId"`
	// A list of tags to apply to the SVM peer relationship, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-storagevirtualmachinepeer.html#cfn-fsx-storagevirtualmachinepeer-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

