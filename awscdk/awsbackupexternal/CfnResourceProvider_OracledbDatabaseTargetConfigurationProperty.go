package awsbackupexternal


// Target configuration for Oracle Database targets discovered by this provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   oracledbDatabaseTargetConfigurationProperty := &OracledbDatabaseTargetConfigurationProperty{
//   	FullBackupAfterDays: jsii.Number(123),
//
//   	// the properties below are optional
//   	BackupChannelCount: jsii.Number(123),
//   	BackupNodeHostName: jsii.String("backupNodeHostName"),
//   	FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   	LogBackupFrequencyInMinutes: jsii.Number(123),
//   	LogRetentionOnHostInHours: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html
//
type CfnResourceProvider_OracledbDatabaseTargetConfigurationProperty struct {
	// Threshold, in days, that decides whether a backup job takes a full or an incremental backup.
	//
	// A full backup is taken when the target's most recent full backup is older than this many days.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-fullbackupafterdays
	//
	FullBackupAfterDays *float64 `field:"required" json:"fullBackupAfterDays" yaml:"fullBackupAfterDays"`
	// Number of parallel channels to use for the backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-backupchannelcount
	//
	BackupChannelCount *float64 `field:"optional" json:"backupChannelCount" yaml:"backupChannelCount"`
	// Hostname of the node to use as the backup leader.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-backupnodehostname
	//
	BackupNodeHostName *string `field:"optional" json:"backupNodeHostName" yaml:"backupNodeHostName"`
	// Optional cron expression that also forces a full backup when no full backup has been taken since it last matched.
	//
	// Evaluated alongside FullBackupAfterDays. Only cron expressions are supported, e.g. cron(0 3 ? * SUN *).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-fullbackupafterscheduleexpression
	//
	FullBackupAfterScheduleExpression *string `field:"optional" json:"fullBackupAfterScheduleExpression" yaml:"fullBackupAfterScheduleExpression"`
	// If log backup is enabled, the frequency for log backup in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-logbackupfrequencyinminutes
	//
	LogBackupFrequencyInMinutes *float64 `field:"optional" json:"logBackupFrequencyInMinutes" yaml:"logBackupFrequencyInMinutes"`
	// The log retention period for the host in hours.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-oracledbdatabasetargetconfiguration-logretentiononhostinhours
	//
	LogRetentionOnHostInHours *float64 `field:"optional" json:"logRetentionOnHostInHours" yaml:"logRetentionOnHostInHours"`
}

