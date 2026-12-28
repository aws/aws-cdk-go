package awsssmguiconnect


// Properties for CfnPreferencesPropsMixin.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { aws_ssmguiconnect as ssmguiconnect } from '@aws-cdk/cfn-property-mixins';
//   const cfnPreferencesMixinProps: ssmguiconnect.CfnPreferencesMixinProps = {
//     connectionRecordingPreferences: {
//       kmsKeyArn: 'kmsKeyArn',
//       recordingDestinations: {
//         s3Buckets: [{
//           bucketName: 'bucketName',
//           bucketOwner: 'bucketOwner',
//         }],
//       },
//     },
//   };
//
// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmguiconnect-preferences.html
//
type CfnPreferencesMixinProps struct {
	// The set of preferences used for recording RDP connections in the requesting AWS account and AWS Region .
	//
	// This includes details such as which S3 bucket recordings are stored in.
	// See: http://docs.aws.amazon.com/AWSCloudFormation/latest/UserGuide/aws-resource-ssmguiconnect-preferences.html#cfn-ssmguiconnect-preferences-connectionrecordingpreferences
	//
	ConnectionRecordingPreferences interface{} `field:"optional" json:"connectionRecordingPreferences" yaml:"connectionRecordingPreferences"`
}

