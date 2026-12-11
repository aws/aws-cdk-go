package awsamplifygen3


// Web hosting settings for the app.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   appWebProperty := &AppWebProperty{
//   	BuildConfig: &BuildConfigProperty{
//   		BuildCommand: jsii.String("buildCommand"),
//   		InstallCommand: jsii.String("installCommand"),
//   		OutputDirectory: jsii.String("outputDirectory"),
//
//   		// the properties below are optional
//   		RootDirectory: jsii.String("rootDirectory"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appweb.html
//
type CfnApp_AppWebProperty struct {
	// How the app's frontend is built.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-amplifygen3-app-appweb.html#cfn-amplifygen3-app-appweb-buildconfig
	//
	BuildConfig interface{} `field:"optional" json:"buildConfig" yaml:"buildConfig"`
}

