package previewawsecsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.ecs@ECSContainerInstanceStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//   const eCSContainerInstanceStateChangeProps: ecs_events.ECSContainerInstanceStateChange.ECSContainerInstanceStateChangeProps = {
//     accountType: ['accountType'],
//     agentConnected: ['agentConnected'],
//     agentUpdateStatus: ['agentUpdateStatus'],
//     attachments: [{
//       details: [{
//         name: ['name'],
//         value: ['value'],
//       }],
//       id: ['id'],
//       status: ['status'],
//       type: ['type'],
//     }],
//     attributes: [{
//       name: ['name'],
//       value: ['value'],
//     }],
//     clusterArn: ['clusterArn'],
//     containerInstanceArn: ['containerInstanceArn'],
//     ec2InstanceId: ['ec2InstanceId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     pendingTasksCount: ['pendingTasksCount'],
//     registeredAt: ['registeredAt'],
//     registeredResources: [{
//       doubleValue: ['doubleValue'],
//       integerValue: ['integerValue'],
//       longValue: ['longValue'],
//       name: ['name'],
//       stringSetValue: ['stringSetValue'],
//       type: ['type'],
//     }],
//     remainingResources: [{
//       doubleValue: ['doubleValue'],
//       integerValue: ['integerValue'],
//       longValue: ['longValue'],
//       name: ['name'],
//       stringSetValue: ['stringSetValue'],
//       type: ['type'],
//     }],
//     runningTasksCount: ['runningTasksCount'],
//     status: ['status'],
//     statusReason: ['statusReason'],
//     updatedAt: ['updatedAt'],
//     version: ['version'],
//     versionInfo: {
//       agentHash: ['agentHash'],
//       agentVersion: ['agentVersion'],
//       dockerVersion: ['dockerVersion'],
//     },
//   };
//
// Experimental.
type ECSContainerInstanceStateChange_ECSContainerInstanceStateChangeProps struct {
	// accountType property.
	//
	// Specify an array of string values to match this event if the actual value of accountType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AccountType *[]*string `field:"optional" json:"accountType" yaml:"accountType"`
	// agentConnected property.
	//
	// Specify an array of string values to match this event if the actual value of agentConnected is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AgentConnected *[]*string `field:"optional" json:"agentConnected" yaml:"agentConnected"`
	// agentUpdateStatus property.
	//
	// Specify an array of string values to match this event if the actual value of agentUpdateStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AgentUpdateStatus *[]*string `field:"optional" json:"agentUpdateStatus" yaml:"agentUpdateStatus"`
	// attachments property.
	//
	// Specify an array of string values to match this event if the actual value of attachments is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attachments *[]*ECSContainerInstanceStateChange_AttachmentDetails `field:"optional" json:"attachments" yaml:"attachments"`
	// attributes property.
	//
	// Specify an array of string values to match this event if the actual value of attributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attributes *[]*ECSContainerInstanceStateChange_AttributesDetails `field:"optional" json:"attributes" yaml:"attributes"`
	// clusterArn property.
	//
	// Specify an array of string values to match this event if the actual value of clusterArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Cluster reference.
	//
	// Experimental.
	ClusterArn *[]*string `field:"optional" json:"clusterArn" yaml:"clusterArn"`
	// containerInstanceArn property.
	//
	// Specify an array of string values to match this event if the actual value of containerInstanceArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerInstanceArn *[]*string `field:"optional" json:"containerInstanceArn" yaml:"containerInstanceArn"`
	// ec2InstanceId property.
	//
	// Specify an array of string values to match this event if the actual value of ec2InstanceId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Ec2InstanceId *[]*string `field:"optional" json:"ec2InstanceId" yaml:"ec2InstanceId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// pendingTasksCount property.
	//
	// Specify an array of string values to match this event if the actual value of pendingTasksCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PendingTasksCount *[]*string `field:"optional" json:"pendingTasksCount" yaml:"pendingTasksCount"`
	// registeredAt property.
	//
	// Specify an array of string values to match this event if the actual value of registeredAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RegisteredAt *[]*string `field:"optional" json:"registeredAt" yaml:"registeredAt"`
	// registeredResources property.
	//
	// Specify an array of string values to match this event if the actual value of registeredResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RegisteredResources *[]*ECSContainerInstanceStateChange_ResourceDetails `field:"optional" json:"registeredResources" yaml:"registeredResources"`
	// remainingResources property.
	//
	// Specify an array of string values to match this event if the actual value of remainingResources is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RemainingResources *[]*ECSContainerInstanceStateChange_ResourceDetails `field:"optional" json:"remainingResources" yaml:"remainingResources"`
	// runningTasksCount property.
	//
	// Specify an array of string values to match this event if the actual value of runningTasksCount is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RunningTasksCount *[]*string `field:"optional" json:"runningTasksCount" yaml:"runningTasksCount"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// statusReason property.
	//
	// Specify an array of string values to match this event if the actual value of statusReason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StatusReason *[]*string `field:"optional" json:"statusReason" yaml:"statusReason"`
	// updatedAt property.
	//
	// Specify an array of string values to match this event if the actual value of updatedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UpdatedAt *[]*string `field:"optional" json:"updatedAt" yaml:"updatedAt"`
	// version property.
	//
	// Specify an array of string values to match this event if the actual value of version is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Version *[]*string `field:"optional" json:"version" yaml:"version"`
	// versionInfo property.
	//
	// Specify an array of string values to match this event if the actual value of versionInfo is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VersionInfo *ECSContainerInstanceStateChange_VersionInfo `field:"optional" json:"versionInfo" yaml:"versionInfo"`
}

