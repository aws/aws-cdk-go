package previewawsvoiceidevents


// Type definition for Session.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const session: voiceid_events.VoiceIdEvaluateSessionAction.Session = {
//     authenticationResult: {
//       audioAggregationEndedAt: ['audioAggregationEndedAt'],
//       audioAggregationStartedAt: ['audioAggregationStartedAt'],
//       authenticationResultId: ['authenticationResultId'],
//       configuration: {
//         acceptanceThreshold: ['acceptanceThreshold'],
//       },
//       decision: ['decision'],
//       score: ['score'],
//     },
//     fraudDetectionResult: {
//       audioAggregationEndedAt: ['audioAggregationEndedAt'],
//       audioAggregationStartedAt: ['audioAggregationStartedAt'],
//       configuration: {
//         riskThreshold: ['riskThreshold'],
//         watchlistId: ['watchlistId'],
//       },
//       decision: ['decision'],
//       fraudDetectionResultId: ['fraudDetectionResultId'],
//       reasons: ['reasons'],
//       riskDetails: {
//         knownFraudsterRisk: {
//           generatedFraudsterId: ['generatedFraudsterId'],
//           riskScore: ['riskScore'],
//         },
//         voiceSpoofingRisk: {
//           riskScore: ['riskScore'],
//         },
//       },
//     },
//     generatedSpeakerId: ['generatedSpeakerId'],
//     sessionId: ['sessionId'],
//     sessionName: ['sessionName'],
//     streamingStatus: ['streamingStatus'],
//   };
//
// Experimental.
type VoiceIdEvaluateSessionAction_Session struct {
	// authenticationResult property.
	//
	// Specify an array of string values to match this event if the actual value of authenticationResult is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AuthenticationResult *VoiceIdEvaluateSessionAction_AuthenticationResult `field:"optional" json:"authenticationResult" yaml:"authenticationResult"`
	// fraudDetectionResult property.
	//
	// Specify an array of string values to match this event if the actual value of fraudDetectionResult is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	FraudDetectionResult *VoiceIdEvaluateSessionAction_FraudDetectionResult `field:"optional" json:"fraudDetectionResult" yaml:"fraudDetectionResult"`
	// generatedSpeakerId property.
	//
	// Specify an array of string values to match this event if the actual value of generatedSpeakerId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GeneratedSpeakerId *[]*string `field:"optional" json:"generatedSpeakerId" yaml:"generatedSpeakerId"`
	// sessionId property.
	//
	// Specify an array of string values to match this event if the actual value of sessionId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SessionId *[]*string `field:"optional" json:"sessionId" yaml:"sessionId"`
	// sessionName property.
	//
	// Specify an array of string values to match this event if the actual value of sessionName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SessionName *[]*string `field:"optional" json:"sessionName" yaml:"sessionName"`
	// streamingStatus property.
	//
	// Specify an array of string values to match this event if the actual value of streamingStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StreamingStatus *[]*string `field:"optional" json:"streamingStatus" yaml:"streamingStatus"`
}

