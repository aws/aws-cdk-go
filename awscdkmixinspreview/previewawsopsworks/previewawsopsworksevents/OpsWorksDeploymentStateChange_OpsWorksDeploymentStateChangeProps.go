package previewawsopsworksevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.opsworks@OpsWorksDeploymentStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as opsworks_events } from '@aws-cdk/mixins-preview/aws-opsworks';
//   const opsWorksDeploymentStateChangeProps: opsworks_events.OpsWorksDeploymentStateChange.OpsWorksDeploymentStateChangeProps = {
//     command: ['command'],
//     deploymentId: ['deploymentId'],
//     duration: ['duration'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     instanceIds: ['instanceIds'],
//     stackId: ['stackId'],
//     status: ['status'],
//   };
//
// Experimental.
type OpsWorksDeploymentStateChange_OpsWorksDeploymentStateChangeProps struct {
	// command property.
	//
	// Specify an array of string values to match this event if the actual value of command is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Command *[]*string `field:"optional" json:"command" yaml:"command"`
	// deployment-id property.
	//
	// Specify an array of string values to match this event if the actual value of deployment-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DeploymentId *[]*string `field:"optional" json:"deploymentId" yaml:"deploymentId"`
	// duration property.
	//
	// Specify an array of string values to match this event if the actual value of duration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Duration *[]*string `field:"optional" json:"duration" yaml:"duration"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// instance-ids property.
	//
	// Specify an array of string values to match this event if the actual value of instance-ids is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceIds *[]*string `field:"optional" json:"instanceIds" yaml:"instanceIds"`
	// stack-id property.
	//
	// Specify an array of string values to match this event if the actual value of stack-id is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StackId *[]*string `field:"optional" json:"stackId" yaml:"stackId"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
}

