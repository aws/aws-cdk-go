package previewawseventsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.events@ScheduledJson event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as events_events } from '@aws-cdk/mixins-preview/aws-events';
//   const scheduledJsonProps: events_events.ScheduledJson.ScheduledJsonProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//   };
//
// Experimental.
type ScheduledJson_ScheduledJsonProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
}

