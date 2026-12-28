package awsbackupexternal


// A script to run after a backup.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   postBackupScriptProperty := &PostBackupScriptProperty{
//   	ScriptParams: jsii.String("scriptParams"),
//   	ScriptPath: jsii.String("scriptPath"),
//   	TimeoutInMinutes: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-postbackupscript.html
//
type CfnResourceTargetPropsMixin_PostBackupScriptProperty struct {
	// Parameters passed to the script.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-postbackupscript.html#cfn-backupexternal-resourcetarget-postbackupscript-scriptparams
	//
	ScriptParams *string `field:"optional" json:"scriptParams" yaml:"scriptParams"`
	// A relative path to a script within the user_scripts folder in the agent installation directory on the server.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-postbackupscript.html#cfn-backupexternal-resourcetarget-postbackupscript-scriptpath
	//
	ScriptPath *string `field:"optional" json:"scriptPath" yaml:"scriptPath"`
	// The timeout for the script in minutes.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-backupexternal-resourcetarget-postbackupscript.html#cfn-backupexternal-resourcetarget-postbackupscript-timeoutinminutes
	//
	TimeoutInMinutes *float64 `field:"optional" json:"timeoutInMinutes" yaml:"timeoutInMinutes"`
}

