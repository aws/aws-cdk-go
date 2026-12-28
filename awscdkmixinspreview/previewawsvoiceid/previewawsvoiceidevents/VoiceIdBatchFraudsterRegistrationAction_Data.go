package previewawsvoiceidevents


// Type definition for Data.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const data: voiceid_events.VoiceIdBatchFraudsterRegistrationAction.Data = {
//     dataAccessRoleArn: ['dataAccessRoleArn'],
//     inputDataConfig: {
//       s3Uri: ['s3Uri'],
//     },
//     outputDataConfig: {
//       kmsKeyId: ['kmsKeyId'],
//       s3Uri: ['s3Uri'],
//     },
//     registrationConfig: {
//       duplicateRegistrationAction: ['duplicateRegistrationAction'],
//       fraudsterSimilarityThreshold: ['fraudsterSimilarityThreshold'],
//       watchlistIds: ['watchlistIds'],
//     },
//   };
//
// Experimental.
type VoiceIdBatchFraudsterRegistrationAction_Data struct {
	// dataAccessRoleArn property.
	//
	// Specify an array of string values to match this event if the actual value of dataAccessRoleArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DataAccessRoleArn *[]*string `field:"optional" json:"dataAccessRoleArn" yaml:"dataAccessRoleArn"`
	// inputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of inputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputDataConfig *VoiceIdBatchFraudsterRegistrationAction_InputDataConfig `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
	// outputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of outputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	OutputDataConfig *VoiceIdBatchFraudsterRegistrationAction_OutputDataConfig `field:"optional" json:"outputDataConfig" yaml:"outputDataConfig"`
	// registrationConfig property.
	//
	// Specify an array of string values to match this event if the actual value of registrationConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RegistrationConfig *VoiceIdBatchFraudsterRegistrationAction_RegistrationConfig `field:"optional" json:"registrationConfig" yaml:"registrationConfig"`
}

