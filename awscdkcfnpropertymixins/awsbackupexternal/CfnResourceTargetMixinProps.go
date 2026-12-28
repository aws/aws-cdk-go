package awsbackupexternal

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Properties for CfnResourceTargetPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   cfnResourceTargetMixinProps := &CfnResourceTargetMixinProps{
//   	Arn: jsii.String("arn"),
//   	Name: jsii.String("name"),
//   	Tags: &[]CfnTag{
//   		&CfnTag{
//   			Key: jsii.String("key"),
//   			Value: jsii.String("value"),
//   		},
//   	},
//   	TargetConfiguration: &ResourceTargetConfigurationProperty{
//   		MssqlDatabase: &MssqlDatabaseTargetConfigurationProperty{
//   			BackupStreamCount: jsii.Number(123),
//   			FullBackupAfterDays: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			IsCopyOnlyFull: jsii.Boolean(false),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   		},
//   		NasFilesystem: &NasFilesystemTargetConfigurationProperty{
//   			AllowUnencryptedDataTransfer: jsii.Boolean(false),
//   		},
//   		OracledbDatabase: &OracledbDatabaseTargetConfigurationProperty{
//   			BackupChannelCount: jsii.Number(123),
//   			BackupNodeHostName: jsii.String("backupNodeHostName"),
//   			FullBackupAfterDays: jsii.Number(123),
//   			FullBackupAfterScheduleExpression: jsii.String("fullBackupAfterScheduleExpression"),
//   			LogBackupFrequencyInMinutes: jsii.Number(123),
//   			LogRetentionOnHostInHours: jsii.Number(123),
//   		},
//   		ServerFilesystem: &ServerFilesystemTargetConfigurationProperty{
//   			BackupConsistency: jsii.String("backupConsistency"),
//   			PostBackupScript: &PostBackupScriptProperty{
//   				ScriptParams: jsii.String("scriptParams"),
//   				ScriptPath: jsii.String("scriptPath"),
//   				TimeoutInMinutes: jsii.Number(123),
//   			},
//   			PreBackupScript: &PreBackupScriptProperty{
//   				ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   				ScriptParams: jsii.String("scriptParams"),
//   				ScriptPath: jsii.String("scriptPath"),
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
type CfnResourceTargetMixinProps struct {
	// The ARN of the resource target.
	//
	// Supplied to adopt an existing discovered target.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-backupexternal-resourcetarget.html#cfn-backupexternal-resourcetarget-arn
	//
	Arn *string `field:"optional" json:"arn" yaml:"arn"`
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

