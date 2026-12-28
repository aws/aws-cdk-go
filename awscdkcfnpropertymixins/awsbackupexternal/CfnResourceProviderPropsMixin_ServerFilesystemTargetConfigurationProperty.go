package awsbackupexternal


// Target configuration for server filesystem targets discovered by this provider.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   serverFilesystemTargetConfigurationProperty := &ServerFilesystemTargetConfigurationProperty{
//   	BackupConsistency: jsii.String("backupConsistency"),
//   	PostBackupScript: &PostBackupScriptProperty{
//   		ScriptParams: jsii.String("scriptParams"),
//   		ScriptPath: jsii.String("scriptPath"),
//   		TimeoutInMinutes: jsii.Number(123),
//   	},
//   	PreBackupScript: &PreBackupScriptProperty{
//   		ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   		ScriptParams: jsii.String("scriptParams"),
//   		ScriptPath: jsii.String("scriptPath"),
//   		TimeoutInMinutes: jsii.Number(123),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverfilesystemtargetconfiguration.html
//
type CfnResourceProviderPropsMixin_ServerFilesystemTargetConfigurationProperty struct {
	// The backup consistency level to use for server filesystem targets.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourceprovider-serverfilesystemtargetconfiguration-backupconsistency
	//
	BackupConsistency *string `field:"optional" json:"backupConsistency" yaml:"backupConsistency"`
	// A script to run after a backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourceprovider-serverfilesystemtargetconfiguration-postbackupscript
	//
	PostBackupScript interface{} `field:"optional" json:"postBackupScript" yaml:"postBackupScript"`
	// A script to run before a backup.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-serverfilesystemtargetconfiguration.html#cfn-backupexternal-resourceprovider-serverfilesystemtargetconfiguration-prebackupscript
	//
	PreBackupScript interface{} `field:"optional" json:"preBackupScript" yaml:"preBackupScript"`
}

