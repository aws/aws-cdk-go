package awsbackupexternal


// Target configuration for VMware VM targets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   vmwareVmTargetConfigurationProperty := &VmwareVmTargetConfigurationProperty{
//   	BackupConsistency: jsii.String("backupConsistency"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-vmwarevmtargetconfiguration.html
//
type CfnResourceTargetPropsMixin_VmwareVmTargetConfigurationProperty struct {
	// The backup consistency level to use for VMware VM targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-vmwarevmtargetconfiguration.html#cfn-backupexternal-resourcetarget-vmwarevmtargetconfiguration-backupconsistency
	//
	BackupConsistency *string `field:"optional" json:"backupConsistency" yaml:"backupConsistency"`
}

