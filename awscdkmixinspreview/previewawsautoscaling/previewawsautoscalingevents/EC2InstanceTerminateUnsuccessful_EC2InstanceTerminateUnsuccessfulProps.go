package previewawsautoscalingevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.autoscaling@EC2InstanceTerminateUnsuccessful event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as autoscaling_events } from '@aws-cdk/mixins-preview/aws-autoscaling';
//   const eC2InstanceTerminateUnsuccessfulProps: autoscaling_events.EC2InstanceTerminateUnsuccessful.EC2InstanceTerminateUnsuccessfulProps = {
//     activityId: ['activityId'],
//     autoScalingGroupName: ['autoScalingGroupName'],
//     cause: ['cause'],
//     description: ['description'],
//     destination: ['destination'],
//     details: {
//       availabilityZone: ['availabilityZone'],
//       subnetId: ['subnetId'],
//     },
//     ec2InstanceId: ['ec2InstanceId'],
//     endTime: ['endTime'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     origin: ['origin'],
//     requestId: ['requestId'],
//     startTime: ['startTime'],
//     statusCode: ['statusCode'],
//     statusMessage: ['statusMessage'],
//   };
//
// Experimental.
type EC2InstanceTerminateUnsuccessful_EC2InstanceTerminateUnsuccessfulProps struct {
	// ActivityId property.
	//
	// Specify an array of string values to match this event if the actual value of ActivityId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ActivityId *[]*string `field:"optional" json:"activityId" yaml:"activityId"`
	// AutoScalingGroupName property.
	//
	// Specify an array of string values to match this event if the actual value of AutoScalingGroupName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the AutoScalingGroup reference.
	//
	// Experimental.
	AutoScalingGroupName *[]*string `field:"optional" json:"autoScalingGroupName" yaml:"autoScalingGroupName"`
	// Cause property.
	//
	// Specify an array of string values to match this event if the actual value of Cause is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cause *[]*string `field:"optional" json:"cause" yaml:"cause"`
	// Description property.
	//
	// Specify an array of string values to match this event if the actual value of Description is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Description *[]*string `field:"optional" json:"description" yaml:"description"`
	// Destination property.
	//
	// Specify an array of string values to match this event if the actual value of Destination is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Destination *[]*string `field:"optional" json:"destination" yaml:"destination"`
	// Details property.
	//
	// Specify an array of string values to match this event if the actual value of Details is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Details *EC2InstanceTerminateUnsuccessful_Details `field:"optional" json:"details" yaml:"details"`
	// EC2InstanceId property.
	//
	// Specify an array of string values to match this event if the actual value of EC2InstanceId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Ec2InstanceId *[]*string `field:"optional" json:"ec2InstanceId" yaml:"ec2InstanceId"`
	// EndTime property.
	//
	// Specify an array of string values to match this event if the actual value of EndTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EndTime *[]*string `field:"optional" json:"endTime" yaml:"endTime"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// Origin property.
	//
	// Specify an array of string values to match this event if the actual value of Origin is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Origin *[]*string `field:"optional" json:"origin" yaml:"origin"`
	// RequestId property.
	//
	// Specify an array of string values to match this event if the actual value of RequestId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// StartTime property.
	//
	// Specify an array of string values to match this event if the actual value of StartTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTime *[]*string `field:"optional" json:"startTime" yaml:"startTime"`
	// StatusCode property.
	//
	// Specify an array of string values to match this event if the actual value of StatusCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusCode *[]*string `field:"optional" json:"statusCode" yaml:"statusCode"`
	// StatusMessage property.
	//
	// Specify an array of string values to match this event if the actual value of StatusMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusMessage *[]*string `field:"optional" json:"statusMessage" yaml:"statusMessage"`
}

