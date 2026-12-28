package previewawsvoiceidevents


// Type definition for StreamingConfiguration.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const streamingConfiguration: voiceid_events.VoiceIdStartSessionAction.StreamingConfiguration = {
//     authenticationMinimumSpeechInSeconds: ['authenticationMinimumSpeechInSeconds'],
//   };
//
// Experimental.
type VoiceIdStartSessionAction_StreamingConfiguration struct {
	// authenticationMinimumSpeechInSeconds property.
	//
	// Specify an array of string values to match this event if the actual value of authenticationMinimumSpeechInSeconds is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AuthenticationMinimumSpeechInSeconds *[]*string `field:"optional" json:"authenticationMinimumSpeechInSeconds" yaml:"authenticationMinimumSpeechInSeconds"`
}

