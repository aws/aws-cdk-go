package awsbackupexternal


// Target configuration for Microsoft SQL Server database targets discovered by this provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   mssqlDatabaseTargetConfigurationProperty := &MssqlDatabaseTargetConfigurationProperty{
//   	FullBackupAfterDays: jsii.Number(123),
//   	IsCopyOnlyFull: jsii.Boolean(false),
//
//   	// the properties below are optional
//   	BackupStreamCount: jsii.Number(123),
//   	FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   	LogBackupFrequencyInMinutes: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html
//
type CfnResourceProvider_MssqlDatabaseTargetConfigurationProperty struct {
	// Threshold, in days, that decides whether a backup job takes a full or an incremental backup.
	//
	// A full backup is taken when the target's most recent full backup is older than this many days.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-mssqldatabasetargetconfiguration-fullbackupafterdays
	//
	FullBackupAfterDays *float64 `field:"required" json:"fullBackupAfterDays" yaml:"fullBackupAfterDays"`
	// Whether to take a copy-only backup, which does not disturb the normal backup sequence.
	//
	// Used during migration from another backup solution.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-mssqldatabasetargetconfiguration-iscopyonlyfull
	//
	IsCopyOnlyFull interface{} `field:"required" json:"isCopyOnlyFull" yaml:"isCopyOnlyFull"`
	// Number of parallel streams to use for the backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-mssqldatabasetargetconfiguration-backupstreamcount
	//
	BackupStreamCount *float64 `field:"optional" json:"backupStreamCount" yaml:"backupStreamCount"`
	// Optional cron expression that also forces a full backup when no full backup has been taken since it last matched.
	//
	// Evaluated alongside FullBackupAfterDays. Only cron expressions are supported, e.g. cron(0 3 ? * SUN *).
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-mssqldatabasetargetconfiguration-fullbackupafterscheduleexpression
	//
	FullBackupAfterScheduleExpression *string `field:"optional" json:"fullBackupAfterScheduleExpression" yaml:"fullBackupAfterScheduleExpression"`
	// If log backup is enabled, the frequency for log backup in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-mssqldatabasetargetconfiguration.html#cfn-backupexternal-resourceprovider-mssqldatabasetargetconfiguration-logbackupfrequencyinminutes
	//
	LogBackupFrequencyInMinutes *float64 `field:"optional" json:"logBackupFrequencyInMinutes" yaml:"logBackupFrequencyInMinutes"`
}

