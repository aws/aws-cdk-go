package awscloudextensions


// Permission to execute a host command.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdkcfnpropertymixins"
//
//   execProperty := &ExecProperty{
//   	Args: &[]*string{
//   		jsii.String("args"),
//   	},
//   	Command: jsii.String("command"),
//   	TimeoutInSeconds: jsii.Number(123),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-exec.html
//
type CfnProfileEntryPropsMixin_ExecProperty struct {
	// Arguments passed to the command.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-exec.html#cfn-cloudextensions-profileentry-exec-args
	//
	Args *[]*string `field:"optional" json:"args" yaml:"args"`
	// The command to execute.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-exec.html#cfn-cloudextensions-profileentry-exec-command
	//
	Command *string `field:"optional" json:"command" yaml:"command"`
	// Maximum time in seconds the command is allowed to run before being terminated.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-exec.html#cfn-cloudextensions-profileentry-exec-timeoutinseconds
	//
	TimeoutInSeconds *float64 `field:"optional" json:"timeoutInSeconds" yaml:"timeoutInSeconds"`
}

