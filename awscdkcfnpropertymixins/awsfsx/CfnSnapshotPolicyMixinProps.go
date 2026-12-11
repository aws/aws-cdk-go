package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnSnapshotPolicyPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnSnapshotPolicyMixinProps := &CfnSnapshotPolicyMixinProps{
//   	Enabled: jsii.Boolean(false),
//   	FileSystemId: jsii.String("fileSystemId"),
//   	Name: jsii.String("name"),
//   	Schedules: &[]interface{}{
//   		&SnapshotPolicyScheduleProperty{
//   			Count: jsii.Number(123),
//   			Name: jsii.String("name"),
//   			Prefix: jsii.String("prefix"),
//   			RetentionPeriod: &SnapshotPolicyRetentionPeriodProperty{
//   				Type: jsii.String("type"),
//   				Value: jsii.Number(123),
//   			},
//   			SnapmirrorLabel: jsii.String("snapmirrorLabel"),
//   		},
//   	},
//   	StorageVirtualMachineId: jsii.String("storageVirtualMachineId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html
//
type CfnSnapshotPolicyMixinProps struct {
	// Whether the snapshot policy is enabled.
	//
	// A disabled policy doesn't create snapshots. If you remove this property from the template, a stack update keeps the current value.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-enabled
	//
	Enabled interface{} `field:"optional" json:"enabled" yaml:"enabled"`
	// The ID of the FSx for ONTAP file system on which to create a file system-scoped snapshot policy.
	//
	// Specify exactly one of FileSystemId or StorageVirtualMachineId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-filesystemid
	//
	FileSystemId *string `field:"optional" json:"fileSystemId" yaml:"fileSystemId"`
	// The name of the snapshot policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The schedules of the snapshot policy.
	//
	// Each schedule creates snapshots on a named ONTAP job schedule and retains a maximum number of them.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-schedules
	//
	Schedules interface{} `field:"optional" json:"schedules" yaml:"schedules"`
	// The ID of the storage virtual machine (SVM) on which to create an SVM-scoped snapshot policy.
	//
	// Specify exactly one of FileSystemId or StorageVirtualMachineId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-storagevirtualmachineid
	//
	StorageVirtualMachineId *string `field:"optional" json:"storageVirtualMachineId" yaml:"storageVirtualMachineId"`
	// A list of tags to apply to the snapshot policy, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapshotpolicy.html#cfn-fsx-snapshotpolicy-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
}

