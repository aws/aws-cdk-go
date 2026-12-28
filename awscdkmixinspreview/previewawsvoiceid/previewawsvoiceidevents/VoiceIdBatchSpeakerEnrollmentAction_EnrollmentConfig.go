package previewawsvoiceidevents


// Type definition for EnrollmentConfig.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const enrollmentConfig: voiceid_events.VoiceIdBatchSpeakerEnrollmentAction.EnrollmentConfig = {
//     existingEnrollmentAction: ['existingEnrollmentAction'],
//     fraudDetectionConfig: {
//       fraudDetectionAction: ['fraudDetectionAction'],
//       fraudDetectionThreshold: ['fraudDetectionThreshold'],
//       watchlistIds: ['watchlistIds'],
//     },
//   };
//
// Experimental.
type VoiceIdBatchSpeakerEnrollmentAction_EnrollmentConfig struct {
	// existingEnrollmentAction property.
	//
	// Specify an array of string values to match this event if the actual value of existingEnrollmentAction is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExistingEnrollmentAction *[]*string `field:"optional" json:"existingEnrollmentAction" yaml:"existingEnrollmentAction"`
	// fraudDetectionConfig property.
	//
	// Specify an array of string values to match this event if the actual value of fraudDetectionConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FraudDetectionConfig *VoiceIdBatchSpeakerEnrollmentAction_FraudDetectionConfig `field:"optional" json:"fraudDetectionConfig" yaml:"fraudDetectionConfig"`
}

