package awsbackupexternal


// Per-target-type configuration applied to targets this provider discovers.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceTargetConfigurationsProperty := &ResourceTargetConfigurationsProperty{
//   	MssqlDatabase: &MssqlDatabaseTargetConfigurationProperty{
//   		FullBackupAfterDays: jsii.Number(123),
//   		IsCopyOnlyFull: jsii.Boolean(false),
//
//   		// the properties below are optional
//   		BackupStreamCount: jsii.Number(123),
//   		FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   		LogBackupFrequencyInMinutes: jsii.Number(123),
//   	},
//   	NasFilesystem: &NasFilesystemTargetConfigurationProperty{
//   		AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   	},
//   	OracledbDatabase: &OracledbDatabaseTargetConfigurationProperty{
//   		FullBackupAfterDays: jsii.Number(123),
//
//   		// the properties below are optional
//   		BackupChannelCount: jsii.Number(123),
//   		BackupNodeHostName: jsii.String("backupNodeHostName"),
//   		FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   		LogBackupFrequencyInMinutes: jsii.Number(123),
//   		LogRetentionOnHostInHours: jsii.Number(123),
//   	},
//   	ServerFilesystem: &ServerFilesystemTargetConfigurationProperty{
//   		BackupConsistency: jsii.String("backupConsistency"),
//   		PostBackupScript: &PostBackupScriptProperty{
//   			ScriptPath: jsii.String("scriptPath"),
//
//   			// the properties below are optional
//   			ScriptParams: jsii.String("scriptParams"),
//   			TimeoutInMinutes: jsii.Number(123),
//   		},
//   		PreBackupScript: &PreBackupScriptProperty{
//   			ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   			ScriptPath: jsii.String("scriptPath"),
//
//   			// the properties below are optional
//   			ScriptParams: jsii.String("scriptParams"),
//   			TimeoutInMinutes: jsii.Number(123),
//   		},
//   	},
//   	VmwareVm: &VmwareVmTargetConfigurationProperty{
//   		BackupConsistency: jsii.String("backupConsistency"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html
//
type CfnResourceProvider_ResourceTargetConfigurationsProperty struct {
	// Target configuration for Microsoft SQL Server database targets discovered by this provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html#cfn-backupexternal-resourceprovider-resourcetargetconfigurations-mssqldatabase
	//
	MssqlDatabase interface{} `field:"optional" json:"mssqlDatabase" yaml:"mssqlDatabase"`
	// Target configuration for NAS filesystem targets discovered by this provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html#cfn-backupexternal-resourceprovider-resourcetargetconfigurations-nasfilesystem
	//
	NasFilesystem interface{} `field:"optional" json:"nasFilesystem" yaml:"nasFilesystem"`
	// Target configuration for Oracle Database targets discovered by this provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html#cfn-backupexternal-resourceprovider-resourcetargetconfigurations-oracledbdatabase
	//
	OracledbDatabase interface{} `field:"optional" json:"oracledbDatabase" yaml:"oracledbDatabase"`
	// Target configuration for server filesystem targets discovered by this provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html#cfn-backupexternal-resourceprovider-resourcetargetconfigurations-serverfilesystem
	//
	ServerFilesystem interface{} `field:"optional" json:"serverFilesystem" yaml:"serverFilesystem"`
	// Target configuration for VMware VM targets discovered by this provider.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-resourcetargetconfigurations.html#cfn-backupexternal-resourceprovider-resourcetargetconfigurations-vmwarevm
	//
	VmwareVm interface{} `field:"optional" json:"vmwareVm" yaml:"vmwareVm"`
}

