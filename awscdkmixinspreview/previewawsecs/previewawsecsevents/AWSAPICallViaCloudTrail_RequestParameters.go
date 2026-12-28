package previewawsecsevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const environment: any;
//   declare const networkBindings: any;
//   declare const resourceRequirements: any;
//   const requestParameters: ecs_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     cluster: ['cluster'],
//     containerInstance: ['containerInstance'],
//     containers: [{
//       containerName: ['containerName'],
//       exitCode: ['exitCode'],
//       networkBindings: [networkBindings],
//       status: ['status'],
//     }],
//     count: ['count'],
//     enableEcsManagedTags: ['enableEcsManagedTags'],
//     executionStoppedAt: ['executionStoppedAt'],
//     launchType: ['launchType'],
//     networkConfiguration: {
//       awsvpcConfiguration: {
//         assignPublicIp: ['assignPublicIp'],
//         subnets: ['subnets'],
//       },
//     },
//     overrides: {
//       containerOverrides: [{
//         command: ['command'],
//         cpu: ['cpu'],
//         environment: [environment],
//         memory: ['memory'],
//         name: ['name'],
//         resourceRequirements: [resourceRequirements],
//       }],
//     },
//     placementConstraints: [{
//       expression: ['expression'],
//       type: ['type'],
//     }],
//     pullStartedAt: ['pullStartedAt'],
//     pullStoppedAt: ['pullStoppedAt'],
//     reason: ['reason'],
//     startedBy: ['startedBy'],
//     status: ['status'],
//     task: ['task'],
//     taskDefinition: ['taskDefinition'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// cluster property.
	//
	// Specify an array of string values to match this event if the actual value of cluster is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Cluster *[]*string `field:"optional" json:"cluster" yaml:"cluster"`
	// containerInstance property.
	//
	// Specify an array of string values to match this event if the actual value of containerInstance is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerInstance *[]*string `field:"optional" json:"containerInstance" yaml:"containerInstance"`
	// containers property.
	//
	// Specify an array of string values to match this event if the actual value of containers is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Containers *[]*AWSAPICallViaCloudTrail_RequestParametersItem1 `field:"optional" json:"containers" yaml:"containers"`
	// count property.
	//
	// Specify an array of string values to match this event if the actual value of count is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Count *[]*string `field:"optional" json:"count" yaml:"count"`
	// enableECSManagedTags property.
	//
	// Specify an array of string values to match this event if the actual value of enableECSManagedTags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EnableEcsManagedTags *[]*string `field:"optional" json:"enableEcsManagedTags" yaml:"enableEcsManagedTags"`
	// executionStoppedAt property.
	//
	// Specify an array of string values to match this event if the actual value of executionStoppedAt is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ExecutionStoppedAt *[]*string `field:"optional" json:"executionStoppedAt" yaml:"executionStoppedAt"`
	// launchType property.
	//
	// Specify an array of string values to match this event if the actual value of launchType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchType *[]*string `field:"optional" json:"launchType" yaml:"launchType"`
	// networkConfiguration property.
	//
	// Specify an array of string values to match this event if the actual value of networkConfiguration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NetworkConfiguration *AWSAPICallViaCloudTrail_NetworkConfiguration `field:"optional" json:"networkConfiguration" yaml:"networkConfiguration"`
	// overrides property.
	//
	// Specify an array of string values to match this event if the actual value of overrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Overrides *AWSAPICallViaCloudTrail_Overrides `field:"optional" json:"overrides" yaml:"overrides"`
	// placementConstraints property.
	//
	// Specify an array of string values to match this event if the actual value of placementConstraints is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PlacementConstraints *[]*AWSAPICallViaCloudTrail_RequestParametersItem `field:"optional" json:"placementConstraints" yaml:"placementConstraints"`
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
	// reason property.
	//
	// Specify an array of string values to match this event if the actual value of reason is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Reason *[]*string `field:"optional" json:"reason" yaml:"reason"`
	// startedBy property.
	//
	// Specify an array of string values to match this event if the actual value of startedBy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartedBy *[]*string `field:"optional" json:"startedBy" yaml:"startedBy"`
	// status property.
	//
	// Specify an array of string values to match this event if the actual value of status is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Status *[]*string `field:"optional" json:"status" yaml:"status"`
	// task property.
	//
	// Specify an array of string values to match this event if the actual value of task is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Task *[]*string `field:"optional" json:"task" yaml:"task"`
	// taskDefinition property.
	//
	// Specify an array of string values to match this event if the actual value of taskDefinition is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TaskDefinition *[]*string `field:"optional" json:"taskDefinition" yaml:"taskDefinition"`
}

