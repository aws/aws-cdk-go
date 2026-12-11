package awsfsx

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnSnapmirrorPolicy`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnSnapmirrorPolicyProps := &CfnSnapmirrorPolicyProps{
//   	Name: jsii.String("name"),
//
//   	// the properties below are optional
//   	FileSystemId: jsii.String("fileSystemId"),
//   	NetworkCompressionEnabled: jsii.Boolean(false),
//   	RetentionRules: &[]interface{}{
//   		&RetentionRuleProperty{
//   			Count: jsii.Number(123),
//   			Label: jsii.String("label"),
//
//   			// the properties below are optional
//   			CreationSchedule: jsii.String("creationSchedule"),
//   		},
//   	},
//   	SnapshotCopyMode: jsii.String("snapshotCopyMode"),
//   	StorageVirtualMachineId: jsii.String("storageVirtualMachineId"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	ThrottleInKbps: jsii.Number(123),
//   	TransferSchedule: jsii.String("transferSchedule"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html
//
type CfnSnapmirrorPolicyProps struct {
	// The name of the SnapMirror policy.
	//
	// Names must be unique within the policy scope.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-name
	//
	Name *string `field:"required" json:"name" yaml:"name"`
	// The ID of the file system the SnapMirror policy is scoped to.
	//
	// Specify either FileSystemId or StorageVirtualMachineId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-filesystemid
	//
	FileSystemId *string `field:"optional" json:"fileSystemId" yaml:"fileSystemId"`
	// Whether SnapMirror compresses data sent over the network.
	//
	// After it is set, it can be changed but not removed; removing it from the template leaves the current setting.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-networkcompressionenabled
	//
	NetworkCompressionEnabled interface{} `field:"optional" json:"networkCompressionEnabled" yaml:"networkCompressionEnabled"`
	// Rules that retain labeled snapshots on the destination, up to 10.
	//
	// After they are set, they can be changed but not removed; removing them from the template, or setting an empty list, leaves the current rules.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-retentionrules
	//
	RetentionRules interface{} `field:"optional" json:"retentionRules" yaml:"retentionRules"`
	// Which snapshots SnapMirror copies.
	//
	// COPY_ALL_SOURCE_SNAPSHOTS and COPY_LATEST_SOURCE_SNAPSHOT create mirror policies and do not allow RetentionRules. NO_CREATE_SNAPSHOT_ON_SOURCE creates a vault policy and requires RetentionRules. Omit for a mirror-vault policy.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-snapshotcopymode
	//
	SnapshotCopyMode *string `field:"optional" json:"snapshotCopyMode" yaml:"snapshotCopyMode"`
	// The ID of the storage virtual machine (SVM) the SnapMirror policy is scoped to.
	//
	// Specify either FileSystemId or StorageVirtualMachineId.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-storagevirtualmachineid
	//
	StorageVirtualMachineId *string `field:"optional" json:"storageVirtualMachineId" yaml:"storageVirtualMachineId"`
	// A list of tags to apply to the SnapMirror policy, with a maximum of 50 tags.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// The maximum transfer throughput in kilobytes per second.
	//
	// 0 means unlimited. After it is set, it can be changed but not removed; removing it from the template leaves the current throttle.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-throttleinkbps
	//
	ThrottleInKbps *float64 `field:"optional" json:"throttleInKbps" yaml:"throttleInKbps"`
	// The name of the ONTAP job schedule for SnapMirror transfers.
	//
	// Omit for no schedule.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-fsx-snapmirrorpolicy.html#cfn-fsx-snapmirrorpolicy-transferschedule
	//
	TransferSchedule *string `field:"optional" json:"transferSchedule" yaml:"transferSchedule"`
}

