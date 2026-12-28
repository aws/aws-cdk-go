package awsbackupexternal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for defining a `CfnResourceTarget`.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   cfnResourceTargetProps := &CfnResourceTargetProps{
//   	Arn: jsii.String("arn"),
//
//   	// the properties below are optional
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetConfiguration: &ResourceTargetConfigurationProperty{
//   		MssqlDatabase: &MssqlDatabaseTargetConfigurationProperty{
//   			FullBackupAfterDays: jsii.Number(123),
//   			IsCopyOnlyFull: jsii.Boolean(false),
//
//   			// the properties below are optional
//   			BackupStreamCount: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   		},
//   		NasFilesystem: &NasFilesystemTargetConfigurationProperty{
//   			AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   		},
//   		OracledbDatabase: &OracledbDatabaseTargetConfigurationProperty{
//   			FullBackupAfterDays: jsii.Number(123),
//
//   			// the properties below are optional
//   			BackupChannelCount: jsii.Number(123),
//   			BackupNodeHostName: jsii.String("backupNodeHostName"),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   			LogRetentionOnHostInHours: jsii.Number(123),
//   		},
//   		ServerFilesystem: &ServerFilesystemTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   			PostBackupScript: &PostBackupScriptProperty{
//   				ScriptPath: jsii.String("scriptPath"),
//
//   				// the properties below are optional
//   				ScriptParams: jsii.String("scriptParams"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   			PreBackupScript: &PreBackupScriptProperty{
//   				ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   				ScriptPath: jsii.String("scriptPath"),
//
//   				// the properties below are optional
//   				ScriptParams: jsii.String("scriptParams"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   		},
//   		VmwareVm: &VmwareVmTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   		},
//   	},
//   	TargetConfigurationSource: jsii.String("targetConfigurationSource"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html
//
type CfnResourceTargetProps struct {
	// The ARN of the resource target.
	//
	// Supplied to adopt an existing discovered target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-arn
	//
	Arn *string `field:"required" json:"arn" yaml:"arn"`
	// A customer-assigned name for the resource target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-name
	//
	Name *string `field:"optional" json:"name" yaml:"name"`
	// The tags associated with the resource target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-tags
	//
	Tags *[]*awscdk.CfnTag `field:"optional" json:"tags" yaml:"tags"`
	// Per-target-type backup configuration.
	//
	// Exactly one member is set, matching TargetType.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-targetconfiguration
	//
	TargetConfiguration interface{} `field:"optional" json:"targetConfiguration" yaml:"targetConfiguration"`
	// Whether the target's backup configuration is inherited from its provider or set on the target itself.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-targetconfigurationsource
	//
	TargetConfigurationSource *string `field:"optional" json:"targetConfigurationSource" yaml:"targetConfigurationSource"`
}

