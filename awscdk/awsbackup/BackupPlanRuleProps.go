package awsbackup

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
	"github.com/aws/aws-cdk-go/awscdk/v2/awsevents"
	"github.com/aws/aws-cdk-go/awscdk/v2/interfaces/interfacesawsbackup"
)

// Properties for a BackupPlanRule.
//
// Example:
//   var plan BackupPlan
//
//   plan.AddRule(backup.NewBackupPlanRule(&BackupPlanRuleProps{
//   	IndexActions: &[]BackupPlanIndexActionProps{
//   		&BackupPlanIndexActionProps{
//   			ResourceTypes: &[]IndexActionResourceType{
//   				backup.IndexActionResourceType_S3(),
//   			},
//   		},
//   	},
//   }))
//
type BackupPlanRuleProps struct {
	// The backup vault where backups are.
	// Default: - use the vault defined at the plan level. If not defined a new
	// common vault for the plan will be created.
	//
	BackupVault interfacesawsbackup.IBackupVaultRef `field:"optional" json:"backupVault" yaml:"backupVault"`
	// The duration after a backup job is successfully started before it must be completed or it is canceled by AWS Backup.
	// Default: - 7 days.
	//
	CompletionWindow awscdk.Duration `field:"optional" json:"completionWindow" yaml:"completionWindow"`
	// Copy operations to perform on recovery points created by this rule.
	// Default: - no copy actions.
	//
	CopyActions *[]*BackupPlanCopyActionProps `field:"optional" json:"copyActions" yaml:"copyActions"`
	// Specifies the duration after creation that a recovery point is deleted.
	//
	// Must be greater than `moveToColdStorageAfter`.
	// Default: - recovery point is never deleted.
	//
	DeleteAfter awscdk.Duration `field:"optional" json:"deleteAfter" yaml:"deleteAfter"`
	// Enables continuous backup and point-in-time restores (PITR).
	//
	// Property `deleteAfter` defines the retention period for the backup. It is mandatory if PITR is enabled.
	// If no value is specified, the retention period is set to 35 days which is the maximum retention period supported by PITR.
	//
	// Property `moveToColdStorageAfter` must not be specified because PITR does not support this option.
	// Default: false.
	//
	EnableContinuousBackup *bool `field:"optional" json:"enableContinuousBackup" yaml:"enableContinuousBackup"`
	// To help search your backups, you can enable Backup indexes by assigning index actions.
	//
	// Currently, you can only have up to a single index action per BackupRule.
	// Default: - no index actions.
	//
	IndexActions *[]*BackupPlanIndexActionProps `field:"optional" json:"indexActions" yaml:"indexActions"`
	// Specifies the duration after creation that a recovery point is moved to cold storage.
	// Default: - recovery point is never moved to cold storage.
	//
	MoveToColdStorageAfter awscdk.Duration `field:"optional" json:"moveToColdStorageAfter" yaml:"moveToColdStorageAfter"`
	// To help organize your resources, you can assign your own metadata to the resources that you create.
	//
	// Each tag is a key-value pair.
	// Default: - no recovery point tags.
	//
	RecoveryPointTags *map[string]*string `field:"optional" json:"recoveryPointTags" yaml:"recoveryPointTags"`
	// A display name for the backup rule.
	// Default: - a CDK generated name.
	//
	RuleName *string `field:"optional" json:"ruleName" yaml:"ruleName"`
	// A CRON expression specifying when AWS Backup initiates a backup job.
	// Default: - no schedule.
	//
	ScheduleExpression awsevents.Schedule `field:"optional" json:"scheduleExpression" yaml:"scheduleExpression"`
	// The timezone in which the schedule expression is set.
	// Default: - UTC.
	//
	ScheduleExpressionTimezone awscdk.TimeZone `field:"optional" json:"scheduleExpressionTimezone" yaml:"scheduleExpressionTimezone"`
	// The duration after a backup is scheduled before a job is canceled if it doesn't start successfully.
	// Default: - 8 hours.
	//
	StartWindow awscdk.Duration `field:"optional" json:"startWindow" yaml:"startWindow"`
}

