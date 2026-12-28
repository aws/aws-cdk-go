package previewawshealthlakeevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.healthlake@ImportJobCompletedWithErrors event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as healthlake_events } from '@aws-cdk/mixins-preview/aws-healthlake';
//   const importJobCompletedWithErrorsProps: healthlake_events.ImportJobCompletedWithErrors.ImportJobCompletedWithErrorsProps = {
//     datastoreId: ['datastoreId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     inputDataConfig: {
//       s3Uri: ['s3Uri'],
//     },
//     jobId: ['jobId'],
//     submitTime: ['submitTime'],
//   };
//
// Experimental.
type ImportJobCompletedWithErrors_ImportJobCompletedWithErrorsProps struct {
	// datastoreId property.
	//
	// Specify an array of string values to match this event if the actual value of datastoreId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DatastoreId *[]*string `field:"optional" json:"datastoreId" yaml:"datastoreId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// inputDataConfig property.
	//
	// Specify an array of string values to match this event if the actual value of inputDataConfig is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InputDataConfig *ImportJobCompletedWithErrors_InputDataConfig `field:"optional" json:"inputDataConfig" yaml:"inputDataConfig"`
	// jobId property.
	//
	// Specify an array of string values to match this event if the actual value of jobId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	JobId *[]*string `field:"optional" json:"jobId" yaml:"jobId"`
	// submitTime property.
	//
	// Specify an array of string values to match this event if the actual value of submitTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SubmitTime *[]*string `field:"optional" json:"submitTime" yaml:"submitTime"`
}

