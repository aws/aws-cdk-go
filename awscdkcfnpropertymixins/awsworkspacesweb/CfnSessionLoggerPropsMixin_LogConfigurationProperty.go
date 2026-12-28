package awsworkspacesweb


// The configuration of the log.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_workspacesweb as workspacesweb } from '@aws-cdk/cfn-property-mixins';
//   const logConfigurationProperty: workspacesweb.CfnSessionLoggerPropsMixin.LogConfigurationProperty = {
//     s3: {
//       bucket: 'bucket',
//       bucketOwner: 'bucketOwner',
//       folderStructure: 'folderStructure',
//       keyPrefix: 'keyPrefix',
//       logFileFormat: 'logFileFormat',
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-logconfiguration.html
//
type CfnSessionLoggerPropsMixin_LogConfigurationProperty struct {
	// The configuration for delivering the logs to S3.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-properties-workspacesweb-sessionlogger-logconfiguration.html#cfn-workspacesweb-sessionlogger-logconfiguration-s3
	//
	S3 interface{} `field:"optional" json:"s3" yaml:"s3"`
}

