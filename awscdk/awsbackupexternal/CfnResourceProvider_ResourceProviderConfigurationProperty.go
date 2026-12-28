package awsbackupexternal


// The provider configuration.
//
// Exactly one member must be set, matching ProviderType.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceProviderConfigurationProperty := &ResourceProviderConfigurationProperty{
//   	MssqlServer: &MssqlServerConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//   	},
//   	NasShare: &NasShareConfigurationProperty{
//   		Protocol: jsii.String("protocol"),
//   		SharePath: jsii.String("sharePath"),
//   	},
//   	OracledbCluster: &OracledbClusterConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//
//   		// the properties below are optional
//   		AlternativeEndpoint: jsii.String("alternativeEndpoint"),
//   	},
//   	OracledbServer: &OracledbServerConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//   	},
//   	ServerHost: &ServerHostConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//   	},
//   	VmwareEsxi: &VmwareEsxiConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//
//   		// the properties below are optional
//   		MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   		MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   		MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   	},
//   	VmwareVcenter: &VmwareVcenterConfigurationProperty{
//   		Endpoint: jsii.String("endpoint"),
//
//   		// the properties below are optional
//   		MaxConcurrentStreamsPerDatastore: jsii.Number(123),
//   		MaxConcurrentVmBackups: jsii.Number(123),
//   		MinFreeDatastoreSpaceForBackupGb: jsii.Number(123),
//   		MinFreeDatastoreSpaceForBackupPercentage: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html
//
type CfnResourceProvider_ResourceProviderConfigurationProperty struct {
	// Provider configuration for a Microsoft SQL Server resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-mssqlserver
	//
	MssqlServer interface{} `field:"optional" json:"mssqlServer" yaml:"mssqlServer"`
	// Provider configuration for a NAS share resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-nasshare
	//
	NasShare interface{} `field:"optional" json:"nasShare" yaml:"nasShare"`
	// Provider configuration for an Oracle RAC cluster resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-oracledbcluster
	//
	OracledbCluster interface{} `field:"optional" json:"oracledbCluster" yaml:"oracledbCluster"`
	// Provider configuration for a standalone Oracle Database server resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-oracledbserver
	//
	OracledbServer interface{} `field:"optional" json:"oracledbServer" yaml:"oracledbServer"`
	// Provider configuration for a server host resource (Windows or Linux).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-serverhost
	//
	ServerHost interface{} `field:"optional" json:"serverHost" yaml:"serverHost"`
	// Provider configuration for a VMware ESXi resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-vmwareesxi
	//
	VmwareEsxi interface{} `field:"optional" json:"vmwareEsxi" yaml:"vmwareEsxi"`
	// Provider configuration for a VMware vCenter resource.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourceproviderconfiguration.html#cfn-backupexternal-resourceprovider-resourceproviderconfiguration-vmwarevcenter
	//
	VmwareVcenter interface{} `field:"optional" json:"vmwareVcenter" yaml:"vmwareVcenter"`
}

