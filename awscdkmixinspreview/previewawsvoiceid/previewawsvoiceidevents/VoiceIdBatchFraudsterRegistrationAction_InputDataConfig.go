package previewawsvoiceidevents


// Type definition for InputDataConfig.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const inputDataConfig: voiceid_events.VoiceIdBatchFraudsterRegistrationAction.InputDataConfig = {
//     s3Uri: ['s3Uri'],
//   };
//
// Experimental.
type VoiceIdBatchFraudsterRegistrationAction_InputDataConfig struct {
	// s3Uri property.
	//
	// Specify an array of string values to match this event if the actual value of s3Uri is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	S3Uri *[]*string `field:"optional" json:"s3Uri" yaml:"s3Uri"`
}

