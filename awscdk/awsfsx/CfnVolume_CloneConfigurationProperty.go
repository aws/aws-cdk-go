package awsfsx


// Creates the volume as an ONTAP FlexClone of an existing volume in the same SVM.
//
// After the volume is created, changing or removing CloneConfiguration isn't supported: the update fails and the clone is unchanged.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cloneConfigurationProperty := &CloneConfigurationProperty{
//   	ParentVolumeId: jsii.String("parentVolumeId"),
//
//   	// the properties below are optional
//   	SnapshotId: jsii.String("snapshotId"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-volume-cloneconfiguration.html
//
type CfnVolume_CloneConfigurationProperty struct {
	// The ID of the volume to clone.
	//
	// It must be in the same storage virtual machine (SVM) as the new volume.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-volume-cloneconfiguration.html#cfn-fsx-volume-cloneconfiguration-parentvolumeid
	//
	ParentVolumeId *string `field:"required" json:"parentVolumeId" yaml:"parentVolumeId"`
	// The ID of a snapshot of the parent volume to clone from.
	//
	// If you omit it, the clone is created from the parent volume's current state. Required when this volume's OntapVolumeType is DP (the parent volume must then also be DP).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-fsx-volume-cloneconfiguration.html#cfn-fsx-volume-cloneconfiguration-snapshotid
	//
	SnapshotId *string `field:"optional" json:"snapshotId" yaml:"snapshotId"`
}

