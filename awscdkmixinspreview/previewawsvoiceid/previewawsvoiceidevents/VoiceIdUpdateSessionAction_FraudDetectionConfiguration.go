package previewawsvoiceidevents


// Type definition for FraudDetectionConfiguration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const fraudDetectionConfiguration: voiceid_events.VoiceIdUpdateSessionAction.FraudDetectionConfiguration = {
//     riskThreshold: ['riskThreshold'],
//     watchlistId: ['watchlistId'],
//   };
//
// Experimental.
type VoiceIdUpdateSessionAction_FraudDetectionConfiguration struct {
	// riskThreshold property.
	//
	// Specify an array of string values to match this event if the actual value of riskThreshold is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RiskThreshold *[]*string `field:"optional" json:"riskThreshold" yaml:"riskThreshold"`
	// watchlistId property.
	//
	// Specify an array of string values to match this event if the actual value of watchlistId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	WatchlistId *[]*string `field:"optional" json:"watchlistId" yaml:"watchlistId"`
}

