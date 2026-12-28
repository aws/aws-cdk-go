package awsbackupexternal


// Provider configuration for a VMware ESXi resource.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   vmwareEsxiConfigurationProperty := &VmwareEsxiConfigurationProperty{
//   	Endpoint: jsii.String("endpoint"),
//
//   	// the properties below are optional
//   	MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   	MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   	MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwareesxiconfiguration.html
//
type CfnResourceProvider_VmwareEsxiConfigurationProperty struct {
	// The network endpoint (IP address, hostname, or FQDN) used to connect to the ESXi host.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwareesxiconfiguration.html#cfn-backupexternal-resourceprovider-vmwareesxiconfiguration-endpoint
	//
	Endpoint *string `field:"required" json:"endpoint" yaml:"endpoint"`
	// Maximum number of concurrent backup streams per datastore.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwareesxiconfiguration.html#cfn-backupexternal-resourceprovider-vmwareesxiconfiguration-maxconcurrentstreamsperdatastore
	//
	MaxConcurrentStreamsPerDatastore *float64 `field:"optional" json:"maxConcurrentStreamsPerDatastore" yaml:"maxConcurrentStreamsPerDatastore"`
	// Minimum GB of free datastore space required for a backup to proceed.
	//
	// Only one of MinFreeDatastoreSpaceForBackupPercentage or MinFreeDatastoreSpaceForBackupGB may be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwareesxiconfiguration.html#cfn-backupexternal-resourceprovider-vmwareesxiconfiguration-minfreedatastorespaceforbackupgb
	//
	MinFreeDatastoreSpaceForBackupGb *float64 `field:"optional" json:"minFreeDatastoreSpaceForBackupGb" yaml:"minFreeDatastoreSpaceForBackupGb"`
	// Minimum percentage of free datastore space required for a backup to proceed.
	//
	// Only one of MinFreeDatastoreSpaceForBackupPercentage or MinFreeDatastoreSpaceForBackupGB may be set.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-vmwareesxiconfiguration.html#cfn-backupexternal-resourceprovider-vmwareesxiconfiguration-minfreedatastorespaceforbackuppercentage
	//
	MinFreeDatastoreSpaceForBackupPercentage *float64 `field:"optional" json:"minFreeDatastoreSpaceForBackupPercentage" yaml:"minFreeDatastoreSpaceForBackupPercentage"`
}

