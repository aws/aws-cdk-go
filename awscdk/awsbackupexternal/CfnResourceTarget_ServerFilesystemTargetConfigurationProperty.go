package awsbackupexternal


// Target configuration for server filesystem targets.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   serverFilesystemTargetConfigurationProperty := &ServerFilesystemTargetConfigurationProperty{
//   	BackupConsistency: jsii.String("backupConsistency"),
//   	PostBackupScript: &PostBackupScriptProperty{
//   		ScriptPath: jsii.String("scriptPath"),
//
//   		// the properties below are optional
//   		ScriptParams: jsii.String("scriptParams"),
//   		TimeoutInMinutes: jsii.Number(123),
//   	},
//   	PreBackupScript: &PreBackupScriptProperty{
//   		ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   		ScriptPath: jsii.String("scriptPath"),
//
//   		// the properties below are optional
//   		ScriptParams: jsii.String("scriptParams"),
//   		TimeoutInMinutes: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-serverfilesystemtargetconfiguration.html
//
type CfnResourceTarget_ServerFilesystemTargetConfigurationProperty struct {
	// The backup consistency level to use for server filesystem targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourcetarget-serverfilesystemtargetconfiguration-backupconsistency
	//
	BackupConsistency *string `field:"optional" json:"backupConsistency" yaml:"backupConsistency"`
	// A script to run after a backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourcetarget-serverfilesystemtargetconfiguration-postbackupscript
	//
	PostBackupScript interface{} `field:"optional" json:"postBackupScript" yaml:"postBackupScript"`
	// A script to run before a backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourcetarget-serverfilesystemtargetconfiguration-prebackupscript
	//
	PreBackupScript interface{} `field:"optional" json:"preBackupScript" yaml:"preBackupScript"`
}

