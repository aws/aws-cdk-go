package previewawsecsevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.ecs@AWSAPICallViaCloudTrail event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const environment: any;
//   declare const inferenceAcceleratorOverrides: any;
//   declare const networkBindings: any;
//   declare const networkInterfaces: any;
//   declare const resourceRequirements: any;
//   declare const tags: any;
//   const aWSAPICallViaCloudTrailProps: ecs_events.AWSAPICallViaCloudTrail.AWSAPICallViaCloudTrailProps = {
//     awsRegion: ['awsRegion'],
//     eventId: ['eventId'],
//     eventMetadata: {
//       region: ['region'],
//       resources: ['resources'],
//       version: ['version'],
//     },
//     eventName: ['eventName'],
//     eventSource: ['eventSource'],
//     eventTime: ['eventTime'],
//     eventType: ['eventType'],
//     eventVersion: ['eventVersion'],
//     requestId: ['requestId'],
//     requestParameters: {
//       cluster: ['cluster'],
//       containerInstance: ['containerInstance'],
//       containers: [{
//         containerName: ['containerName'],
//         exitCode: ['exitCode'],
//         networkBindings: [networkBindings],
//         status: ['status'],
//       }],
//       count: ['count'],
//       enableEcsManagedTags: ['enableEcsManagedTags'],
//       executionStoppedAt: ['executionStoppedAt'],
//       launchType: ['launchType'],
//       networkConfiguration: {
//         awsvpcConfiguration: {
//           assignPublicIp: ['assignPublicIp'],
//           subnets: ['subnets'],
//         },
//       },
//       overrides: {
//         containerOverrides: [{
//           command: ['command'],
//           cpu: ['cpu'],
//           environment: [environment],
//           memory: ['memory'],
//           name: ['name'],
//           resourceRequirements: [resourceRequirements],
//         }],
//       },
//       placementConstraints: [{
//         expression: ['expression'],
//         type: ['type'],
//       }],
//       pullStartedAt: ['pullStartedAt'],
//       pullStoppedAt: ['pullStoppedAt'],
//       reason: ['reason'],
//       startedBy: ['startedBy'],
//       status: ['status'],
//       task: ['task'],
//       taskDefinition: ['taskDefinition'],
//     },
//     responseElements: {
//       acknowledgment: ['acknowledgment'],
//       endpoint: ['endpoint'],
//       failures: ['failures'],
//       tasks: [{
//         attachments: [{
//           details: [{
//             name: ['name'],
//             value: ['value'],
//           }],
//           id: ['id'],
//           status: ['status'],
//           type: ['type'],
//         }],
//         clusterArn: ['clusterArn'],
//         containerInstanceArn: ['containerInstanceArn'],
//         containers: [{
//           containerArn: ['containerArn'],
//           cpu: ['cpu'],
//           image: ['image'],
//           lastStatus: ['lastStatus'],
//           memory: ['memory'],
//           name: ['name'],
//           networkInterfaces: [networkInterfaces],
//           taskArn: ['taskArn'],
//         }],
//         cpu: ['cpu'],
//         createdAt: ['createdAt'],
//         desiredStatus: ['desiredStatus'],
//         group: ['group'],
//         lastStatus: ['lastStatus'],
//         launchType: ['launchType'],
//         memory: ['memory'],
//         overrides: {
//           containerOverrides: [{
//             command: ['command'],
//             cpu: ['cpu'],
//             environment: [environment],
//             memory: ['memory'],
//             name: ['name'],
//             resourceRequirements: [resourceRequirements],
//           }],
//           inferenceAcceleratorOverrides: [inferenceAcceleratorOverrides],
//         },
//         platformVersion: ['platformVersion'],
//         startedBy: ['startedBy'],
//         tags: [tags],
//         taskArn: ['taskArn'],
//         taskDefinitionArn: ['taskDefinitionArn'],
//         version: ['version'],
//       }],
//       telemetryEndpoint: ['telemetryEndpoint'],
//     },
//     sourceIpAddress: ['sourceIpAddress'],
//     userAgent: ['userAgent'],
//     userIdentity: {
//       accessKeyId: ['accessKeyId'],
//       accountId: ['accountId'],
//       arn: ['arn'],
//       invokedBy: ['invokedBy'],
//       principalId: ['principalId'],
//       sessionContext: {
//         attributes: {
//           creationDate: ['creationDate'],
//           mfaAuthenticated: ['mfaAuthenticated'],
//         },
//         sessionIssuer: {
//           accountId: ['accountId'],
//           arn: ['arn'],
//           principalId: ['principalId'],
//           type: ['type'],
//           userName: ['userName'],
//         },
//         webIdFederationData: ['webIdFederationData'],
//       },
//       type: ['type'],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_AWSAPICallViaCloudTrailProps struct {
	// awsRegion property.
	//
	// Specify an array of string values to match this event if the actual value of awsRegion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AwsRegion *[]*string `field:"optional" json:"awsRegion" yaml:"awsRegion"`
	// eventID property.
	//
	// Specify an array of string values to match this event if the actual value of eventID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventId *[]*string `field:"optional" json:"eventId" yaml:"eventId"`
	// EventBridge event metadata.
	// Default: - -.
	//
	// Experimental.
	EventMetadata *awscdk.AWSEventMetadataProps `field:"optional" json:"eventMetadata" yaml:"eventMetadata"`
	// eventName property.
	//
	// Specify an array of string values to match this event if the actual value of eventName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventName *[]*string `field:"optional" json:"eventName" yaml:"eventName"`
	// eventSource property.
	//
	// Specify an array of string values to match this event if the actual value of eventSource is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventSource *[]*string `field:"optional" json:"eventSource" yaml:"eventSource"`
	// eventTime property.
	//
	// Specify an array of string values to match this event if the actual value of eventTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventTime *[]*string `field:"optional" json:"eventTime" yaml:"eventTime"`
	// eventType property.
	//
	// Specify an array of string values to match this event if the actual value of eventType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventType *[]*string `field:"optional" json:"eventType" yaml:"eventType"`
	// eventVersion property.
	//
	// Specify an array of string values to match this event if the actual value of eventVersion is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	EventVersion *[]*string `field:"optional" json:"eventVersion" yaml:"eventVersion"`
	// requestID property.
	//
	// Specify an array of string values to match this event if the actual value of requestID is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestId *[]*string `field:"optional" json:"requestId" yaml:"requestId"`
	// requestParameters property.
	//
	// Specify an array of string values to match this event if the actual value of requestParameters is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	RequestParameters *AWSAPICallViaCloudTrail_RequestParameters `field:"optional" json:"requestParameters" yaml:"requestParameters"`
	// responseElements property.
	//
	// Specify an array of string values to match this event if the actual value of responseElements is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ResponseElements *AWSAPICallViaCloudTrail_ResponseElements `field:"optional" json:"responseElements" yaml:"responseElements"`
	// sourceIPAddress property.
	//
	// Specify an array of string values to match this event if the actual value of sourceIPAddress is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SourceIpAddress *[]*string `field:"optional" json:"sourceIpAddress" yaml:"sourceIpAddress"`
	// userAgent property.
	//
	// Specify an array of string values to match this event if the actual value of userAgent is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserAgent *[]*string `field:"optional" json:"userAgent" yaml:"userAgent"`
	// userIdentity property.
	//
	// Specify an array of string values to match this event if the actual value of userIdentity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserIdentity *AWSAPICallViaCloudTrail_UserIdentity `field:"optional" json:"userIdentity" yaml:"userIdentity"`
}

