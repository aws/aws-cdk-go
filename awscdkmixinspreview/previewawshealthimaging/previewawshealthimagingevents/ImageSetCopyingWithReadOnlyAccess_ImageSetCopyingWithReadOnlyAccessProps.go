package previewawshealthimagingevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.healthimaging@ImageSetCopyingWithReadOnlyAccess event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as healthimaging_events } from '@aws-cdk/mixins-preview/aws-healthimaging';
//   const imageSetCopyingWithReadOnlyAccessProps: healthimaging_events.ImageSetCopyingWithReadOnlyAccess.ImageSetCopyingWithReadOnlyAccessProps = {
//     datastoreId: ['datastoreId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     imageSetId: ['imageSetId'],
//     imageSetState: ['imageSetState'],
//     imageSetWorkflowStatus: ['imageSetWorkflowStatus'],
//     imagingVersion: ['imagingVersion'],
//   };
//
// Experimental.
type ImageSetCopyingWithReadOnlyAccess_ImageSetCopyingWithReadOnlyAccessProps struct {
	// datastoreId property.
	//
	// Specify an array of string values to match this event if the actual value of datastoreId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Datastore reference.
	//
	// Experimental.
	DatastoreId *[]*string `field:"optional" json:"datastoreId" yaml:"datastoreId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// imageSetId property.
	//
	// Specify an array of string values to match this event if the actual value of imageSetId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageSetId *[]*string `field:"optional" json:"imageSetId" yaml:"imageSetId"`
	// imageSetState property.
	//
	// Specify an array of string values to match this event if the actual value of imageSetState is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageSetState *[]*string `field:"optional" json:"imageSetState" yaml:"imageSetState"`
	// imageSetWorkflowStatus property.
	//
	// Specify an array of string values to match this event if the actual value of imageSetWorkflowStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageSetWorkflowStatus *[]*string `field:"optional" json:"imageSetWorkflowStatus" yaml:"imageSetWorkflowStatus"`
	// imagingVersion property.
	//
	// Specify an array of string values to match this event if the actual value of imagingVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImagingVersion *[]*string `field:"optional" json:"imagingVersion" yaml:"imagingVersion"`
}

