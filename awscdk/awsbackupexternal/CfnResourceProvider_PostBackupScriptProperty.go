package awsbackupexternal


// A script to run after a backup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   postBackupScriptProperty := &PostBackupScriptProperty{
//   	ScriptPath: jsii.String("scriptPath"),
//
//   	// the properties below are optional
//   	ScriptParams: jsii.String("scriptParams"),
//   	TimeoutInMinutes: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-postbackupscript.html
//
type CfnResourceProvider_PostBackupScriptProperty struct {
	// A relative path to a script within the user_scripts folder in the agent installation directory on the server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-postbackupscript.html#cfn-backupexternal-resourceprovider-postbackupscript-scriptpath
	//
	ScriptPath *string `field:"required" json:"scriptPath" yaml:"scriptPath"`
	// Parameters passed to the script.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-postbackupscript.html#cfn-backupexternal-resourceprovider-postbackupscript-scriptparams
	//
	ScriptParams *string `field:"optional" json:"scriptParams" yaml:"scriptParams"`
	// The timeout for the script in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourceprovider-postbackupscript.html#cfn-backupexternal-resourceprovider-postbackupscript-timeoutinminutes
	//
	TimeoutInMinutes *float64 `field:"optional" json:"timeoutInMinutes" yaml:"timeoutInMinutes"`
}

