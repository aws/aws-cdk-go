package previewawscloudformationevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.cloudformation@CloudFormationHookInvocationProgress event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as cloudformation_events } from '@aws-cdk/mixins-preview/aws-cloudformation';
//   const cloudFormationHookInvocationProgressProps: cloudformation_events.CloudFormationHookInvocationProgress.CloudFormationHookInvocationProgressProps = {
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     hookDetail: {
//       description: ['description'],
//       documentationUrl: ['documentationUrl'],
//       failureMode: ['failureMode'],
//       hookTypeArn: ['hookTypeArn'],
//       hookTypeName: ['hookTypeName'],
//       hookVersion: ['hookVersion'],
//       sourceUrl: ['sourceUrl'],
//     },
//     result: {
//       data: ['data'],
//     },
//     status: ['status'],
//     statusReason: ['statusReason'],
//     targetDetail: {
//       targetAction: ['targetAction'],
//       targetId: ['targetId'],
//       targetInvocationPoint: ['targetInvocationPoint'],
//       targetName: ['targetName'],
//       targetType: ['targetType'],
//     },
//   };
//
// Experimental.
type CloudFormationHookInvocationProgress_CloudFormationHookInvocationProgressProps struct {
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// hook-detail property.
	//
	// Specify an array of string values to match this event if the actual value of hook-detail is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HookDetail *CloudFormationHookInvocationProgress_HookDetail `field:"optional" json:"hookDetail" yaml:"hookDetail"`
	// result property.
	//
	// Specify an array of string values to match this event if the actual value of result is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Result *CloudFormationHookInvocationProgress_Result `field:"optional" json:"result" yaml:"result"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// status-reason property.
	//
	// Specify an array of string values to match this event if the actual value of status-reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusReason *[]*string `field:"optional" json:"statusReason" yaml:"statusReason"`
	// target-detail property.
	//
	// Specify an array of string values to match this event if the actual value of target-detail is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TargetDetail *CloudFormationHookInvocationProgress_TargetDetail `field:"optional" json:"targetDetail" yaml:"targetDetail"`
}

