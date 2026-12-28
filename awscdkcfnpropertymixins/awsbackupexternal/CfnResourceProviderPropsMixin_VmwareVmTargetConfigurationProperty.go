package awsbackupexternal


// Target configuration for VMware VM targets discovered by this provider.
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevmtargetconfiguration.html
//
type CfnResourceProviderPropsMixin_VmwareVmTargetConfigurationProperty struct {
	// The backup consistency level to use for VMware VM targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevmtargetconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevmtargetconfiguration-backupconsistency
	//
	BackupConsistency *string `field:"optional" json:"backupConsistency" yaml:"backupConsistency"`
}

