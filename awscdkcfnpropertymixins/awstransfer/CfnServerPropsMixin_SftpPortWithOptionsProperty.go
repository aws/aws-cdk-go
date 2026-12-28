package awstransfer


// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_transfer as transfer } from '@aws-cdk/cfn-property-mixins';
//   const sftpPortWithOptionsProperty: transfer.CfnServerPropsMixin.SftpPortWithOptionsProperty = {
//     communicationMode: 'communicationMode',
//     sftpPort: 123,
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-server-sftpportwithoptions.html
//
type CfnServerPropsMixin_SftpPortWithOptionsProperty struct {
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-server-sftpportwithoptions.html#cfn-transfer-server-sftpportwithoptions-communicationmode
	//
	CommunicationMode *string `field:"optional" json:"communicationMode" yaml:"communicationMode"`
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-transfer-server-sftpportwithoptions.html#cfn-transfer-server-sftpportwithoptions-sftpport
	//
	SftpPort *float64 `field:"optional" json:"sftpPort" yaml:"sftpPort"`
}

