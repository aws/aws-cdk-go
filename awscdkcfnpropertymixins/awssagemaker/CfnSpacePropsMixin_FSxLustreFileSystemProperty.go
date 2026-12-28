package awssagemaker


// A custom file system in Amazon FSx for Lustre.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_sagemaker as sagemaker } from '@aws-cdk/cfn-property-mixins';
//   const fSxLustreFileSystemProperty: sagemaker.CfnSpacePropsMixin.FSxLustreFileSystemProperty = {
//     fileSystemId: 'fileSystemId',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-fsxlustrefilesystem.html
//
type CfnSpacePropsMixin_FSxLustreFileSystemProperty struct {
	// Amazon FSx for Lustre file system ID.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-sagemaker-space-fsxlustrefilesystem.html#cfn-sagemaker-space-fsxlustrefilesystem-filesystemid
	//
	FileSystemId *string `field:"optional" json:"fileSystemId" yaml:"fileSystemId"`
}

