package awsbackupexternal


// Per-target-type backup configuration.
//
// Exactly one member is set, matching TargetType.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   resourceTargetConfigurationProperty := &ResourceTargetConfigurationProperty{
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
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html
//
type CfnResourceTarget_ResourceTargetConfigurationProperty struct {
	// Target configuration for Microsoft SQL Server database targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html#cfn-backupexternal-resourcetarget-resourcetargetconfiguration-mssqldatabase
	//
	MssqlDatabase interface{} `field:"optional" json:"mssqlDatabase" yaml:"mssqlDatabase"`
	// Target configuration for NAS filesystem targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html#cfn-backupexternal-resourcetarget-resourcetargetconfiguration-nasfilesystem
	//
	NasFilesystem interface{} `field:"optional" json:"nasFilesystem" yaml:"nasFilesystem"`
	// Target configuration for Oracle Database targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html#cfn-backupexternal-resourcetarget-resourcetargetconfiguration-oracledbdatabase
	//
	OracledbDatabase interface{} `field:"optional" json:"oracledbDatabase" yaml:"oracledbDatabase"`
	// Target configuration for server filesystem targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html#cfn-backupexternal-resourcetarget-resourcetargetconfiguration-serverfilesystem
	//
	ServerFilesystem interface{} `field:"optional" json:"serverFilesystem" yaml:"serverFilesystem"`
	// Target configuration for VMware VM targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-resourcetargetconfiguration.html#cfn-backupexternal-resourcetarget-resourcetargetconfiguration-vmwarevm
	//
	VmwareVm interface{} `field:"optional" json:"vmwareVm" yaml:"vmwareVm"`
}

