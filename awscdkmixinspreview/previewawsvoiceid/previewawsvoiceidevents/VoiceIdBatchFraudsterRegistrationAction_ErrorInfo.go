package previewawsvoiceidevents


// Type definition for ErrorInfo.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const errorInfo: voiceid_events.VoiceIdBatchFraudsterRegistrationAction.ErrorInfo = {
//     errorCode: ['errorCode'],
//     errorMessage: ['errorMessage'],
//     errorType: ['errorType'],
//   };
//
// Experimental.
type VoiceIdBatchFraudsterRegistrationAction_ErrorInfo struct {
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// errorMessage property.
	//
	// Specify an array of string values to match this event if the actual value of errorMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorMessage *[]*string `field:"optional" json:"errorMessage" yaml:"errorMessage"`
	// errorType property.
	//
	// Specify an array of string values to match this event if the actual value of errorType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorType *[]*string `field:"optional" json:"errorType" yaml:"errorType"`
}

