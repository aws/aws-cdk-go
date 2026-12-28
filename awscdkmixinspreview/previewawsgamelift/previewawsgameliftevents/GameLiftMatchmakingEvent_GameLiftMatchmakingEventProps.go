package previewawsgameliftevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.gamelift@GameLiftMatchmakingEvent event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as gamelift_events } from '@aws-cdk/mixins-preview/aws-gamelift';
//   const gameLiftMatchmakingEventProps: gamelift_events.GameLiftMatchmakingEvent.GameLiftMatchmakingEventProps = {
//     acceptanceRequired: ['acceptanceRequired'],
//     acceptanceTimeout: ['acceptanceTimeout'],
//     customEventData: ['customEventData'],
//     estimatedWaitMillis: ['estimatedWaitMillis'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     gameSessionInfo: {
//       gameSessionArn: ['gameSessionArn'],
//       ipAddress: ['ipAddress'],
//       players: [{
//         playerId: ['playerId'],
//         team: ['team'],
//       }],
//       port: ['port'],
//     },
//     matchId: ['matchId'],
//     message: ['message'],
//     reason: ['reason'],
//     ruleEvaluationMetrics: [{
//       failedCount: ['failedCount'],
//       passedCount: ['passedCount'],
//       ruleName: ['ruleName'],
//     }],
//     tickets: [{
//       players: [{
//         playerId: ['playerId'],
//         team: ['team'],
//       }],
//       startTime: ['startTime'],
//       ticketId: ['ticketId'],
//     }],
//     type: ['type'],
//   };
//
// Experimental.
type GameLiftMatchmakingEvent_GameLiftMatchmakingEventProps struct {
	// acceptanceRequired property.
	//
	// Specify an array of string values to match this event if the actual value of acceptanceRequired is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AcceptanceRequired *[]*string `field:"optional" json:"acceptanceRequired" yaml:"acceptanceRequired"`
	// acceptanceTimeout property.
	//
	// Specify an array of string values to match this event if the actual value of acceptanceTimeout is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AcceptanceTimeout *[]*string `field:"optional" json:"acceptanceTimeout" yaml:"acceptanceTimeout"`
	// customEventData property.
	//
	// Specify an array of string values to match this event if the actual value of customEventData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CustomEventData *[]*string `field:"optional" json:"customEventData" yaml:"customEventData"`
	// estimatedWaitMillis property.
	//
	// Specify an array of string values to match this event if the actual value of estimatedWaitMillis is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EstimatedWaitMillis *[]*string `field:"optional" json:"estimatedWaitMillis" yaml:"estimatedWaitMillis"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// gameSessionInfo property.
	//
	// Specify an array of string values to match this event if the actual value of gameSessionInfo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	GameSessionInfo *GameLiftMatchmakingEvent_GameSessionInfo `field:"optional" json:"gameSessionInfo" yaml:"gameSessionInfo"`
	// matchId property.
	//
	// Specify an array of string values to match this event if the actual value of matchId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MatchId *[]*string `field:"optional" json:"matchId" yaml:"matchId"`
	// message property.
	//
	// Specify an array of string values to match this event if the actual value of message is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Message *[]*string `field:"optional" json:"message" yaml:"message"`
	// reason property.
	//
	// Specify an array of string values to match this event if the actual value of reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
	// ruleEvaluationMetrics property.
	//
	// Specify an array of string values to match this event if the actual value of ruleEvaluationMetrics is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RuleEvaluationMetrics *[]*GameLiftMatchmakingEvent_RuleEvaluationMetrics `field:"optional" json:"ruleEvaluationMetrics" yaml:"ruleEvaluationMetrics"`
	// tickets property.
	//
	// Specify an array of string values to match this event if the actual value of tickets is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tickets *[]*GameLiftMatchmakingEvent_Ticket `field:"optional" json:"tickets" yaml:"tickets"`
	// type property.
	//
	// Specify an array of string values to match this event if the actual value of type is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Type *[]*string `field:"optional" json:"type" yaml:"type"`
}

