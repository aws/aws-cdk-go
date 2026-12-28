package previewawsrdsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.rds@RDSDBInstanceEvent event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as rds_events } from '@aws-cdk/mixins-preview/aws-rds';
//   const rDSDBInstanceEventProps: rds_events.RDSDBInstanceEvent.RDSDBInstanceEventProps = {
//     date: ['date'],
//     eventCategories: ['eventCategories'],
//     eventId: ['eventId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     message: ['message'],
//     sourceArn: ['sourceArn'],
//     sourceIdentifier: ['sourceIdentifier'],
//     sourceType: ['sourceType'],
//     tags: {
//       tagsKey: 'tags',
//     },
//   };
//
// Experimental.
type RDSDBInstanceEvent_RDSDBInstanceEventProps struct {
	// Date property.
	//
	// Specify an array of string values to match this event if the actual value of Date is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Date *[]*string `field:"optional" json:"date" yaml:"date"`
	// EventCategories property.
	//
	// Specify an array of string values to match this event if the actual value of EventCategories is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventCategories *[]*string `field:"optional" json:"eventCategories" yaml:"eventCategories"`
	// EventID property.
	//
	// Specify an array of string values to match this event if the actual value of EventID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventId *[]*string `field:"optional" json:"eventId" yaml:"eventId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// Message property.
	//
	// Specify an array of string values to match this event if the actual value of Message is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Message *[]*string `field:"optional" json:"message" yaml:"message"`
	// SourceArn property.
	//
	// Specify an array of string values to match this event if the actual value of SourceArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceArn *[]*string `field:"optional" json:"sourceArn" yaml:"sourceArn"`
	// SourceIdentifier property.
	//
	// Specify an array of string values to match this event if the actual value of SourceIdentifier is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIdentifier *[]*string `field:"optional" json:"sourceIdentifier" yaml:"sourceIdentifier"`
	// SourceType property.
	//
	// Specify an array of string values to match this event if the actual value of SourceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceType *[]*string `field:"optional" json:"sourceType" yaml:"sourceType"`
	// Tags property.
	//
	// Specify an array of string values to match this event if the actual value of Tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *map[string]*string `field:"optional" json:"tags" yaml:"tags"`
}

