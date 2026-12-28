package previewawsdatasyncevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.datasync@DataSyncTaskExecutionStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as datasync_events } from '@aws-cdk/mixins-preview/aws-datasync';
//   const dataSyncTaskExecutionStateChangeProps: datasync_events.DataSyncTaskExecutionStateChange.DataSyncTaskExecutionStateChangeProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     state: ['state'],
//   };
//
// Experimental.
type DataSyncTaskExecutionStateChange_DataSyncTaskExecutionStateChangeProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// State property.
	//
	// Specify an array of string values to match this event if the actual value of State is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	State *[]*string `field:"optional" json:"state" yaml:"state"`
}

