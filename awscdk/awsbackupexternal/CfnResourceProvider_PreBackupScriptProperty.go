package awsbackupexternal


// A script to run before a backup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   preBackupScriptProperty := &PreBackupScriptProperty{
//   	ContinueBackupOnScriptFailure: jsii.Boolean(false),
//   	ScriptPath: jsii.String("scriptPath"),
//
//   	// the properties below are optional
//   	ScriptParams: jsii.String("scriptParams"),
//   	TimeoutInMinutes: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-prebackupscript.html
//
type CfnResourceProvider_PreBackupScriptProperty struct {
	// Whether to continue the backup even if the pre-backup script fails.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-prebackupscript.html#cfn-backupexternal-resourceprovider-prebackupscript-continuebackuponscriptfailure
	//
	ContinueBackupOnScriptFailure interface{} `field:"required" json:"continueBackupOnScriptFailure" yaml:"continueBackupOnScriptFailure"`
	// A relative path to a script within the user_scripts folder in the agent installation directory on the server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-prebackupscript.html#cfn-backupexternal-resourceprovider-prebackupscript-scriptpath
	//
	ScriptPath *string `field:"required" json:"scriptPath" yaml:"scriptPath"`
	// Parameters passed to the script.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-prebackupscript.html#cfn-backupexternal-resourceprovider-prebackupscript-scriptparams
	//
	ScriptParams *string `field:"optional" json:"scriptParams" yaml:"scriptParams"`
	// The timeout for the script in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-prebackupscript.html#cfn-backupexternal-resourceprovider-prebackupscript-timeoutinminutes
	//
	TimeoutInMinutes *float64 `field:"optional" json:"timeoutInMinutes" yaml:"timeoutInMinutes"`
}

