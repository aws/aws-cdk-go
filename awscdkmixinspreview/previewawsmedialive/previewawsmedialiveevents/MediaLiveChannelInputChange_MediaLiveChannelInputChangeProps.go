package previewawsmedialiveevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.medialive@MediaLiveChannelInputChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as medialive_events } from '@aws-cdk/mixins-preview/aws-medialive';
//   const mediaLiveChannelInputChangeProps: medialive_events.MediaLiveChannelInputChange.MediaLiveChannelInputChangeProps = {
//     activeInputAttachmentName: ['activeInputAttachmentName'],
//     activeInputSwitchActionName: ['activeInputSwitchActionName'],
//     channelArn: ['channelArn'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     message: ['message'],
//     pipeline: ['pipeline'],
//   };
//
// Experimental.
type MediaLiveChannelInputChange_MediaLiveChannelInputChangeProps struct {
	// active_input_attachment_name property.
	//
	// Specify an array of string values to match this event if the actual value of active_input_attachment_name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActiveInputAttachmentName *[]*string `field:"optional" json:"activeInputAttachmentName" yaml:"activeInputAttachmentName"`
	// active_input_switch_action_name property.
	//
	// Specify an array of string values to match this event if the actual value of active_input_switch_action_name is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActiveInputSwitchActionName *[]*string `field:"optional" json:"activeInputSwitchActionName" yaml:"activeInputSwitchActionName"`
	// channel_arn property.
	//
	// Specify an array of string values to match this event if the actual value of channel_arn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Channel reference.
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
}

