package awscloudextensions


// Access to the host filesystem.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import "github.com/aws/aws-cdk-go/awscdk"
//
//   filesystemProperty := &FilesystemProperty{
//   	AccessMode: jsii.String("accessMode"),
//
//   	// the properties below are optional
//   	CreateMode: jsii.String("createMode"),
//   	Directory: jsii.String("directory"),
//   	Paths: &[]*string{
//   		jsii.String("paths"),
//   	},
//   }
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-filesystem.html
//
type CfnProfileEntry_FilesystemProperty struct {
	// The level of filesystem access requested.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-filesystem.html#cfn-cloudextensions-profileentry-filesystem-accessmode
	//
	AccessMode *string `field:"required" json:"accessMode" yaml:"accessMode"`
	// Controls the visibility of files created by the extension.
	//
	// Required when AccessMode is READ_WRITE.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-filesystem.html#cfn-cloudextensions-profileentry-filesystem-createmode
	//
	CreateMode *string `field:"optional" json:"createMode" yaml:"createMode"`
	// A base directory path.
	//
	// If provided, grants access to this directory and its contents.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-filesystem.html#cfn-cloudextensions-profileentry-filesystem-directory
	//
	Directory *string `field:"optional" json:"directory" yaml:"directory"`
	// Specific file paths to grant access to.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-cloudextensions-profileentry-filesystem.html#cfn-cloudextensions-profileentry-filesystem-paths
	//
	Paths *[]*string `field:"optional" json:"paths" yaml:"paths"`
}

