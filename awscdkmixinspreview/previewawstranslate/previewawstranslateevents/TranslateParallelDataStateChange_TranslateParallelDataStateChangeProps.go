package previewawstranslateevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.translate@TranslateParallelDataStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as translate_events } from '@aws-cdk/mixins-preview/aws-translate';
//   const translateParallelDataStateChangeProps: translate_events.TranslateParallelDataStateChange.TranslateParallelDataStateChangeProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     jobId: ['jobId'],
//     jobStatus: ['jobStatus'],
//   };
//
// Experimental.
type TranslateParallelDataStateChange_TranslateParallelDataStateChangeProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// jobId property.
	//
	// Specify an array of string values to match this event if the actual value of jobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobId *[]*string `field:"optional" json:"jobId" yaml:"jobId"`
	// jobStatus property.
	//
	// Specify an array of string values to match this event if the actual value of jobStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobStatus *[]*string `field:"optional" json:"jobStatus" yaml:"jobStatus"`
}

