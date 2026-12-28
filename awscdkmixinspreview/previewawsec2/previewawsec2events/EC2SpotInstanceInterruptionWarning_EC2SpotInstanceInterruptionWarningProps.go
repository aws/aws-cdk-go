package previewawsec2events

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.ec2@EC2SpotInstanceInterruptionWarning event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ec2_events } from '@aws-cdk/mixins-preview/aws-ec2';
//   const eC2SpotInstanceInterruptionWarningProps: ec2_events.EC2SpotInstanceInterruptionWarning.EC2SpotInstanceInterruptionWarningProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     instanceAction: ['instanceAction'],
//     instanceId: ['instanceId'],
//   };
//
// Experimental.
type EC2SpotInstanceInterruptionWarning_EC2SpotInstanceInterruptionWarningProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// instance-action property.
	//
	// Specify an array of string values to match this event if the actual value of instance-action is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceAction *[]*string `field:"optional" json:"instanceAction" yaml:"instanceAction"`
	// instance-id property.
	//
	// Specify an array of string values to match this event if the actual value of instance-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Instance reference.
	//
	// Experimental.
	InstanceId *[]*string `field:"optional" json:"instanceId" yaml:"instanceId"`
}

