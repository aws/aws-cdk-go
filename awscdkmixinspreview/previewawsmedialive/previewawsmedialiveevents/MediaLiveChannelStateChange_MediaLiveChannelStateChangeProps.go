package previewawsmedialiveevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.medialive@MediaLiveChannelStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as medialive_events } from '@aws-cdk/mixins-preview/aws-medialive';
//   const mediaLiveChannelStateChangeProps: medialive_events.MediaLiveChannelStateChange.MediaLiveChannelStateChangeProps = {
//     channelArn: ['channelArn'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     message: ['message'],
//     pipeline: ['pipeline'],
//     pipelinesRunningCount: ['pipelinesRunningCount'],
//     state: ['state'],
//   };
//
// Experimental.
type MediaLiveChannelStateChange_MediaLiveChannelStateChangeProps struct {
	// channel_arn property.
	//
	// Specify an array of string values to match this event if the actual value of channel_arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ChannelArn *[]*string `field:"optional" json:"channelArn" yaml:"channelArn"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// message property.
	//
	// Specify an array of string values to match this event if the actual value of message is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Message *[]*string `field:"optional" json:"message" yaml:"message"`
	// pipeline property.
	//
	// Specify an array of string values to match this event if the actual value of pipeline is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Pipeline *[]*string `field:"optional" json:"pipeline" yaml:"pipeline"`
	// pipelines_running_count property.
	//
	// Specify an array of string values to match this event if the actual value of pipelines_running_count is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PipelinesRunningCount *[]*string `field:"optional" json:"pipelinesRunningCount" yaml:"pipelinesRunningCount"`
	// state property.
	//
	// Specify an array of string values to match this event if the actual value of state is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
}

