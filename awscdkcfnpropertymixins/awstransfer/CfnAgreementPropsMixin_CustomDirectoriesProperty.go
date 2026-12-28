package awstransfer


// Specifies a separate directory for each type of file to store for an AS2 message.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//   const customDirectoriesProperty: transfer.CfnAgreementPropsMixin.CustomDirectoriesProperty = {
//     failedFilesDirectory: 'failedFilesDirectory',
//     mdnFilesDirectory: 'mdnFilesDirectory',
//     payloadFilesDirectory: 'payloadFilesDirectory',
//     statusFilesDirectory: 'statusFilesDirectory',
//     temporaryFilesDirectory: 'temporaryFilesDirectory',
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html
//
type CfnAgreementPropsMixin_CustomDirectoriesProperty struct {
	// Specifies a location to store the failed files for an AS2 message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html#cfn-transfer-agreement-customdirectories-failedfilesdirectory
	//
	FailedFilesDirectory *string `field:"optional" json:"failedFilesDirectory" yaml:"failedFilesDirectory"`
	// Specifies a location to store the MDN file for an AS2 message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html#cfn-transfer-agreement-customdirectories-mdnfilesdirectory
	//
	MdnFilesDirectory *string `field:"optional" json:"mdnFilesDirectory" yaml:"mdnFilesDirectory"`
	// Specifies a location to store the payload file for an AS2 message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html#cfn-transfer-agreement-customdirectories-payloadfilesdirectory
	//
	PayloadFilesDirectory *string `field:"optional" json:"payloadFilesDirectory" yaml:"payloadFilesDirectory"`
	// Specifies a location to store the status file for an AS2 message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html#cfn-transfer-agreement-customdirectories-statusfilesdirectory
	//
	StatusFilesDirectory *string `field:"optional" json:"statusFilesDirectory" yaml:"statusFilesDirectory"`
	// Specifies a location to store the temporary processing file for an AS2 message.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-agreement-customdirectories.html#cfn-transfer-agreement-customdirectories-temporaryfilesdirectory
	//
	TemporaryFilesDirectory *string `field:"optional" json:"temporaryFilesDirectory" yaml:"temporaryFilesDirectory"`
}

