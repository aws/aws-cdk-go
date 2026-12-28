package previewawsecsevents


// Type definition for ResponseElements.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const environment: any;
//   declare const inferenceAcceleratorOverrides: any;
//   declare const networkInterfaces: any;
//   declare const resourceRequirements: any;
//   declare const tags: any;
//   const responseElements: ecs_events.AWSAPICallViaCloudTrail.ResponseElements = {
//     acknowledgment: ['acknowledgment'],
//     endpoint: ['endpoint'],
//     failures: ['failures'],
//     tasks: [{
//       attachments: [{
//         details: [{
//           name: ['name'],
//           value: ['value'],
//         }],
//         id: ['id'],
//         status: ['status'],
//         type: ['type'],
//       }],
//       clusterArn: ['clusterArn'],
//       containerInstanceArn: ['containerInstanceArn'],
//       containers: [{
//         containerArn: ['containerArn'],
//         cpu: ['cpu'],
//         image: ['image'],
//         lastStatus: ['lastStatus'],
//         memory: ['memory'],
//         name: ['name'],
//         networkInterfaces: [networkInterfaces],
//         taskArn: ['taskArn'],
//       }],
//       cpu: ['cpu'],
//       createdAt: ['createdAt'],
//       desiredStatus: ['desiredStatus'],
//       group: ['group'],
//       lastStatus: ['lastStatus'],
//       launchType: ['launchType'],
//       memory: ['memory'],
//       overrides: {
//         containerOverrides: [{
//           command: ['command'],
//           cpu: ['cpu'],
//           environment: [environment],
//           memory: ['memory'],
//           name: ['name'],
//           resourceRequirements: [resourceRequirements],
//         }],
//         inferenceAcceleratorOverrides: [inferenceAcceleratorOverrides],
//       },
//       platformVersion: ['platformVersion'],
//       startedBy: ['startedBy'],
//       tags: [tags],
//       taskArn: ['taskArn'],
//       taskDefinitionArn: ['taskDefinitionArn'],
//       version: ['version'],
//     }],
//     telemetryEndpoint: ['telemetryEndpoint'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_ResponseElements struct {
	// acknowledgment property.
	//
	// Specify an array of string values to match this event if the actual value of acknowledgment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Acknowledgment *[]*string `field:"optional" json:"acknowledgment" yaml:"acknowledgment"`
	// endpoint property.
	//
	// Specify an array of string values to match this event if the actual value of endpoint is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Endpoint *[]*string `field:"optional" json:"endpoint" yaml:"endpoint"`
	// failures property.
	//
	// Specify an array of string values to match this event if the actual value of failures is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Failures *[]*string `field:"optional" json:"failures" yaml:"failures"`
	// tasks property.
	//
	// Specify an array of string values to match this event if the actual value of tasks is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tasks *[]*AWSAPICallViaCloudTrail_ResponseElementsItem `field:"optional" json:"tasks" yaml:"tasks"`
	// telemetryEndpoint property.
	//
	// Specify an array of string values to match this event if the actual value of telemetryEndpoint is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TelemetryEndpoint *[]*string `field:"optional" json:"telemetryEndpoint" yaml:"telemetryEndpoint"`
}

