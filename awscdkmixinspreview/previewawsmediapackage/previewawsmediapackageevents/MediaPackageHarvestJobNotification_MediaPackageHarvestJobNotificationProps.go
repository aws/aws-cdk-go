package previewawsmediapackageevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.mediapackage@MediaPackageHarvestJobNotification event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as mediapackage_events } from '@aws-cdk/mixins-preview/aws-mediapackage';
//   const mediaPackageHarvestJobNotificationProps: mediapackage_events.MediaPackageHarvestJobNotification.MediaPackageHarvestJobNotificationProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     harvestJob: {
//       arn: ['arn'],
//       createdAt: ['createdAt'],
//       endTime: ['endTime'],
//       id: ['id'],
//       originEndpointId: ['originEndpointId'],
//       s3Destination: {
//         bucketName: ['bucketName'],
//         manifestKey: ['manifestKey'],
//         roleArn: ['roleArn'],
//       },
//       startTime: ['startTime'],
//       status: ['status'],
//     },
//   };
//
// Experimental.
type MediaPackageHarvestJobNotification_MediaPackageHarvestJobNotificationProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// harvest_job property.
	//
	// Specify an array of string values to match this event if the actual value of harvest_job is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HarvestJob *MediaPackageHarvestJobNotification_HarvestJob `field:"optional" json:"harvestJob" yaml:"harvestJob"`
}

