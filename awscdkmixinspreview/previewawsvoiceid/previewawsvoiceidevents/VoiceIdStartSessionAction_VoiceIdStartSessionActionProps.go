package previewawsvoiceidevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.voiceid@VoiceIdStartSessionAction event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as voiceid_events } from '@aws-cdk/mixins-preview/aws-voiceid';
//   const voiceIdStartSessionActionProps: voiceid_events.VoiceIdStartSessionAction.VoiceIdStartSessionActionProps = {
//     action: ['action'],
//     domainId: ['domainId'],
//     errorInfo: {
//       errorCode: ['errorCode'],
//       errorMessage: ['errorMessage'],
//       errorType: ['errorType'],
//     },
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     session: {
//       authenticationAudioProgress: {
//         audioAggregationEndedAt: ['audioAggregationEndedAt'],
//         audioAggregationStartedAt: ['audioAggregationStartedAt'],
//       },
//       authenticationConfiguration: {
//         acceptanceThreshold: ['acceptanceThreshold'],
//       },
//       enrollmentAudioProgress: {
//         audioAggregationEndedAt: ['audioAggregationEndedAt'],
//         audioAggregationStartedAt: ['audioAggregationStartedAt'],
//         audioAggregationStatus: ['audioAggregationStatus'],
//       },
//       fraudDetectionAudioProgress: {
//         audioAggregationEndedAt: ['audioAggregationEndedAt'],
//         audioAggregationStartedAt: ['audioAggregationStartedAt'],
//       },
//       fraudDetectionConfiguration: {
//         riskThreshold: ['riskThreshold'],
//         watchlistId: ['watchlistId'],
//       },
//       generatedSpeakerId: ['generatedSpeakerId'],
//       sessionId: ['sessionId'],
//       sessionName: ['sessionName'],
//       streamingConfiguration: {
//         authenticationMinimumSpeechInSeconds: ['authenticationMinimumSpeechInSeconds'],
//       },
//     },
//     sourceId: ['sourceId'],
//     status: ['status'],
//     systemAttributes: {
//       awsConnectOriginalContactArn: ['awsConnectOriginalContactArn'],
//     },
//   };
//
// Experimental.
type VoiceIdStartSessionAction_VoiceIdStartSessionActionProps struct {
	// action property.
	//
	// Specify an array of string values to match this event if the actual value of action is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Action *[]*string `field:"optional" json:"action" yaml:"action"`
	// domainId property.
	//
	// Specify an array of string values to match this event if the actual value of domainId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Domain reference.
	//
	// Experimental.
	DomainId *[]*string `field:"optional" json:"domainId" yaml:"domainId"`
	// errorInfo property.
	//
	// Specify an array of string values to match this event if the actual value of errorInfo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorInfo *VoiceIdStartSessionAction_ErrorInfo `field:"optional" json:"errorInfo" yaml:"errorInfo"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// session property.
	//
	// Specify an array of string values to match this event if the actual value of session is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Session *VoiceIdStartSessionAction_Session `field:"optional" json:"session" yaml:"session"`
	// sourceId property.
	//
	// Specify an array of string values to match this event if the actual value of sourceId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceId *[]*string `field:"optional" json:"sourceId" yaml:"sourceId"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// systemAttributes property.
	//
	// Specify an array of string values to match this event if the actual value of systemAttributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SystemAttributes *VoiceIdStartSessionAction_SystemAttributes `field:"optional" json:"systemAttributes" yaml:"systemAttributes"`
}

