package awsbackupexternal


// Provider configuration for a VMware vCenter resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   vmwareVcenterConfigurationProperty := &VmwareVcenterConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//
//   	// the properties below are optional
//   	MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   	MaxConcurrentVmBackups: jsii.Number(123),
//   	MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   	MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html
//
type CfnResourceProvider_VmwareVcenterConfigurationProperty struct {
	// The network endpoint (IP address, hostname, or FQDN) used to connect to the vCenter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevcenterconfiguration-endpoint
	//
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// Maximum number of concurrent backup streams per datastore.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevcenterconfiguration-maxconcurrentstreamsperdatastore
	//
	MaxConcurrentStreamsPerDatastore *float64 `field:"optional" json:"maxConcurrentStreamsPerDatastore" yaml:"maxConcurrentStreamsPerDatastore"`
	// Maximum number of VMs that can be backed up concurrently from a vCenter.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevcenterconfiguration-maxconcurrentvmbackups
	//
	MaxConcurrentVmBackups *float64 `field:"optional" json:"maxConcurrentVmBackups" yaml:"maxConcurrentVmBackups"`
	// Minimum GB of free datastore space required for a backup to proceed.
	//
	// Only one of MinFreeDatastoreSpaceForBackupPercentage or MinFreeDatastoreSpaceForBackupGB may be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevcenterconfiguration-minfreedatastorespaceforbackupgb
	//
	MinFreeDatastoreSpaceForBackupGb *float64 `field:"optional" json:"minFreeDatastoreSpaceForBackupGb" yaml:"minFreeDatastoreSpaceForBackupGb"`
	// Minimum percentage of free datastore space required for a backup to proceed.
	//
	// Only one of MinFreeDatastoreSpaceForBackupPercentage or MinFreeDatastoreSpaceForBackupGB may be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwarevcenterconfiguration.html#cfn-backupexternal-resourceprovider-vmwarevcenterconfiguration-minfreedatastorespaceforbackuppercentage
	//
	MinFreeDatastoreSpaceForBackupPercentage *float64 `field:"optional" json:"minFreeDatastoreSpaceForBackupPercentage" yaml:"minFreeDatastoreSpaceForBackupPercentage"`
}

