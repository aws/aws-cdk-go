package awsamplifygen3


// How the app's frontend is built.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   buildConfigProperty := &BuildConfigProperty{
//   	BuildCommand: jsii.String("buildCommand"),
//   	InstallCommand: jsii.String("installCommand"),
//   	OutputDirectory: jsii.String("outputDirectory"),
//
//   	// the properties below are optional
//   	RootDirectory: jsii.String("rootDirectory"),
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-buildconfig.html
//
type CfnApp_BuildConfigProperty struct {
	// The command that builds the app.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-buildconfig.html#cfn-amplifygen3-app-buildconfig-buildcommand
	//
	BuildCommand *string `field:"required" json:"buildCommand" yaml:"buildCommand"`
	// The command that installs dependencies.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-buildconfig.html#cfn-amplifygen3-app-buildconfig-installcommand
	//
	InstallCommand *string `field:"required" json:"installCommand" yaml:"installCommand"`
	// The directory that the build writes its output to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-buildconfig.html#cfn-amplifygen3-app-buildconfig-outputdirectory
	//
	OutputDirectory *string `field:"required" json:"outputDirectory" yaml:"outputDirectory"`
	// The directory, relative to the repository root, that the build runs in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-buildconfig.html#cfn-amplifygen3-app-buildconfig-rootdirectory
	//
	RootDirectory *string `field:"optional" json:"rootDirectory" yaml:"rootDirectory"`
}

