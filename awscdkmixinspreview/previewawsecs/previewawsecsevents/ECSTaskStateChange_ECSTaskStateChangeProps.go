package previewawsecsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.ecs@ECSTaskStateChange event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//   const eCSTaskStateChangeProps: ecs_events.ECSTaskStateChange.ECSTaskStateChangeProps = {
//     attachments: [{
//       details: {
//         name: ['name'],
//         value: ['value'],
//       },
//       id: ['id'],
//       status: ['status'],
//       type: ['type'],
//     }],
//     attributes: [{
//       name: ['name'],
//       value: ['value'],
//     }],
//     availabilityZone: ['availabilityZone'],
//     clusterArn: ['clusterArn'],
//     connectivity: ['connectivity'],
//     connectivityAt: ['connectivityAt'],
//     containerInstanceArn: ['containerInstanceArn'],
//     containers: [{
//       containerArn: ['containerArn'],
//       cpu: ['cpu'],
//       exitCode: ['exitCode'],
//       gpuIds: ['gpuIds'],
//       image: ['image'],
//       imageDigest: ['imageDigest'],
//       lastStatus: ['lastStatus'],
//       memory: ['memory'],
//       memoryReservation: ['memoryReservation'],
//       name: ['name'],
//       networkBindings: [{
//         bindIp: ['bindIp'],
//         containerPort: ['containerPort'],
//         hostPort: ['hostPort'],
//         protocol: ['protocol'],
//       }],
//       networkInterfaces: [{
//         attachmentId: ['attachmentId'],
//         ipv6Address: ['ipv6Address'],
//         privateIpv4Address: ['privateIpv4Address'],
//       }],
//       reason: ['reason'],
//       runtimeId: ['runtimeId'],
//       taskArn: ['taskArn'],
//     }],
//     cpu: ['cpu'],
//     createdAt: ['createdAt'],
//     desiredStatus: ['desiredStatus'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     executionStoppedAt: ['executionStoppedAt'],
//     group: ['group'],
//     lastStatus: ['lastStatus'],
//     launchType: ['launchType'],
//     memory: ['memory'],
//     overrides: {
//       containerOverrides: [{
//         command: ['command'],
//         cpu: ['cpu'],
//         environment: [{
//           environmentKey: 'environment',
//         }],
//         memory: ['memory'],
//         name: ['name'],
//       }],
//     },
//     platformVersion: ['platformVersion'],
//     pullStartedAt: ['pullStartedAt'],
//     pullStoppedAt: ['pullStoppedAt'],
//     startedAt: ['startedAt'],
//     startedBy: ['startedBy'],
//     stopCode: ['stopCode'],
//     stoppedAt: ['stoppedAt'],
//     stoppedReason: ['stoppedReason'],
//     stoppingAt: ['stoppingAt'],
//     taskArn: ['taskArn'],
//     taskDefinitionArn: ['taskDefinitionArn'],
//     updatedAt: ['updatedAt'],
//     version: ['version'],
//   };
//
// Experimental.
type ECSTaskStateChange_ECSTaskStateChangeProps struct {
	// attachments property.
	//
	// Specify an array of string values to match this event if the actual value of attachments is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attachments *[]*ECSTaskStateChange_AttachmentDetails `field:"optional" json:"attachments" yaml:"attachments"`
	// attributes property.
	//
	// Specify an array of string values to match this event if the actual value of attributes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Attributes *[]*ECSTaskStateChange_AttributesDetails `field:"optional" json:"attributes" yaml:"attributes"`
	// availabilityZone property.
	//
	// Specify an array of string values to match this event if the actual value of availabilityZone is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AvailabilityZone *[]*string `field:"optional" json:"availabilityZone" yaml:"availabilityZone"`
	// clusterArn property.
	//
	// Specify an array of string values to match this event if the actual value of clusterArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Filter with the Cluster reference.
	//
	// Experimental.
	ClusterArn *[]*string `field:"optional" json:"clusterArn" yaml:"clusterArn"`
	// connectivity property.
	//
	// Specify an array of string values to match this event if the actual value of connectivity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Connectivity *[]*string `field:"optional" json:"connectivity" yaml:"connectivity"`
	// connectivityAt property.
	//
	// Specify an array of string values to match this event if the actual value of connectivityAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ConnectivityAt *[]*string `field:"optional" json:"connectivityAt" yaml:"connectivityAt"`
	// containerInstanceArn property.
	//
	// Specify an array of string values to match this event if the actual value of containerInstanceArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerInstanceArn *[]*string `field:"optional" json:"containerInstanceArn" yaml:"containerInstanceArn"`
	// containers property.
	//
	// Specify an array of string values to match this event if the actual value of containers is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Containers *[]*ECSTaskStateChange_ContainerDetails `field:"optional" json:"containers" yaml:"containers"`
	// cpu property.
	//
	// Specify an array of string values to match this event if the actual value of cpu is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cpu *[]*string `field:"optional" json:"cpu" yaml:"cpu"`
	// createdAt property.
	//
	// Specify an array of string values to match this event if the actual value of createdAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	CreatedAt *[]*string `field:"optional" json:"createdAt" yaml:"createdAt"`
	// desiredStatus property.
	//
	// Specify an array of string values to match this event if the actual value of desiredStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DesiredStatus *[]*string `field:"optional" json:"desiredStatus" yaml:"desiredStatus"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// executionStoppedAt property.
	//
	// Specify an array of string values to match this event if the actual value of executionStoppedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionStoppedAt *[]*string `field:"optional" json:"executionStoppedAt" yaml:"executionStoppedAt"`
	// group property.
	//
	// Specify an array of string values to match this event if the actual value of group is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Group *[]*string `field:"optional" json:"group" yaml:"group"`
	// lastStatus property.
	//
	// Specify an array of string values to match this event if the actual value of lastStatus is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LastStatus *[]*string `field:"optional" json:"lastStatus" yaml:"lastStatus"`
	// launchType property.
	//
	// Specify an array of string values to match this event if the actual value of launchType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchType *[]*string `field:"optional" json:"launchType" yaml:"launchType"`
	// memory property.
	//
	// Specify an array of string values to match this event if the actual value of memory is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Memory *[]*string `field:"optional" json:"memory" yaml:"memory"`
	// overrides property.
	//
	// Specify an array of string values to match this event if the actual value of overrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Overrides *ECSTaskStateChange_Overrides `field:"optional" json:"overrides" yaml:"overrides"`
	// platformVersion property.
	//
	// Specify an array of string values to match this event if the actual value of platformVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PlatformVersion *[]*string `field:"optional" json:"platformVersion" yaml:"platformVersion"`
	// pullStartedAt property.
	//
	// Specify an array of string values to match this event if the actual value of pullStartedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PullStartedAt *[]*string `field:"optional" json:"pullStartedAt" yaml:"pullStartedAt"`
	// pullStoppedAt property.
	//
	// Specify an array of string values to match this event if the actual value of pullStoppedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PullStoppedAt *[]*string `field:"optional" json:"pullStoppedAt" yaml:"pullStoppedAt"`
	// startedAt property.
	//
	// Specify an array of string values to match this event if the actual value of startedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartedAt *[]*string `field:"optional" json:"startedAt" yaml:"startedAt"`
	// startedBy property.
	//
	// Specify an array of string values to match this event if the actual value of startedBy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartedBy *[]*string `field:"optional" json:"startedBy" yaml:"startedBy"`
	// stopCode property.
	//
	// Specify an array of string values to match this event if the actual value of stopCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StopCode *[]*string `field:"optional" json:"stopCode" yaml:"stopCode"`
	// stoppedAt property.
	//
	// Specify an array of string values to match this event if the actual value of stoppedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppedAt *[]*string `field:"optional" json:"stoppedAt" yaml:"stoppedAt"`
	// stoppedReason property.
	//
	// Specify an array of string values to match this event if the actual value of stoppedReason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppedReason *[]*string `field:"optional" json:"stoppedReason" yaml:"stoppedReason"`
	// stoppingAt property.
	//
	// Specify an array of string values to match this event if the actual value of stoppingAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StoppingAt *[]*string `field:"optional" json:"stoppingAt" yaml:"stoppingAt"`
	// taskArn property.
	//
	// Specify an array of string values to match this event if the actual value of taskArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskArn *[]*string `field:"optional" json:"taskArn" yaml:"taskArn"`
	// taskDefinitionArn property.
	//
	// Specify an array of string values to match this event if the actual value of taskDefinitionArn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskDefinitionArn *[]*string `field:"optional" json:"taskDefinitionArn" yaml:"taskDefinitionArn"`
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
}

