package previewawsautoscalingevents

import (
	"github.com/aws/aws-cdk-go/awscdk/v2"
)

// Props type for aws.autoscaling@AWSAPICallViaCloudTrail event.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as autoscaling_events } from '@aws-cdk/mixins-preview/aws-autoscaling';
//
//   declare const alarms: any;
//   declare const failedScheduledActions: any;
//   declare const failedScheduledUpdateGroupActions: any;
//   declare const lifecycleHookSpecificationList: any;
//   declare const overrides: any;
//   declare const scheduledUpdateGroupActions: any;
//   const aWSAPICallViaCloudTrailProps: autoscaling_events.AWSAPICallViaCloudTrail.AWSAPICallViaCloudTrailProps = {
//     awsRegion: ['awsRegion'],
//     errorCode: ['errorCode'],
//     errorMessage: ['errorMessage'],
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
//       adjustmentType: ['adjustmentType'],
//       autoScalingGroupName: ['autoScalingGroupName'],
//       availabilityZones: ['availabilityZones'],
//       breachThreshold: ['breachThreshold'],
//       defaultCooldown: ['defaultCooldown'],
//       desiredCapacity: ['desiredCapacity'],
//       forceDelete: ['forceDelete'],
//       granularity: ['granularity'],
//       healthCheckGracePeriod: ['healthCheckGracePeriod'],
//       healthCheckType: ['healthCheckType'],
//       honorCooldown: ['honorCooldown'],
//       imageId: ['imageId'],
//       instanceIds: ['instanceIds'],
//       instanceType: ['instanceType'],
//       launchConfigurationName: ['launchConfigurationName'],
//       launchTemplate: {
//         launchTemplateName: ['launchTemplateName'],
//       },
//       lifecycleHookSpecificationList: [lifecycleHookSpecificationList],
//       loadBalancerNames: ['loadBalancerNames'],
//       maxSize: ['maxSize'],
//       metrics: ['metrics'],
//       metricValue: ['metricValue'],
//       minSize: ['minSize'],
//       mixedInstancesPolicy: {
//         instancesDistribution: {
//           onDemandAllocationStrategy: ['onDemandAllocationStrategy'],
//           onDemandBaseCapacity: ['onDemandBaseCapacity'],
//           onDemandPercentageAboveBaseCapacity: ['onDemandPercentageAboveBaseCapacity'],
//           spotAllocationStrategy: ['spotAllocationStrategy'],
//           spotInstancePools: ['spotInstancePools'],
//         },
//         launchTemplate: {
//           launchTemplateSpecification: {
//             launchTemplateName: ['launchTemplateName'],
//             version: ['version'],
//           },
//           overrides: [overrides],
//         },
//       },
//       newInstancesProtectedFromScaleIn: ['newInstancesProtectedFromScaleIn'],
//       notificationTypes: ['notificationTypes'],
//       policyName: ['policyName'],
//       policyType: ['policyType'],
//       protectedFromScaleIn: ['protectedFromScaleIn'],
//       scalingAdjustment: ['scalingAdjustment'],
//       scheduledActionName: ['scheduledActionName'],
//       scheduledActionNames: ['scheduledActionNames'],
//       scheduledUpdateGroupActions: [scheduledUpdateGroupActions],
//       securityGroups: ['securityGroups'],
//       serviceLinkedRoleArn: ['serviceLinkedRoleArn'],
//       spotPrice: ['spotPrice'],
//       startTime: ['startTime'],
//       stepAdjustments: [{
//         metricIntervalLowerBound: ['metricIntervalLowerBound'],
//         scalingAdjustment: ['scalingAdjustment'],
//       }],
//       tags: [{
//         key: ['key'],
//         propagateAtLaunch: ['propagateAtLaunch'],
//         resourceId: ['resourceId'],
//         resourceType: ['resourceType'],
//         value: ['value'],
//       }],
//       targetGroupArns: ['targetGroupArns'],
//       targetTrackingConfiguration: {
//         customizedMetricSpecification: {
//           dimensions: [{
//             name: ['name'],
//             value: ['value'],
//           }],
//           metricName: ['metricName'],
//           namespace: ['namespace'],
//           statistic: ['statistic'],
//           unit: ['unit'],
//         },
//         predefinedMetricSpecification: {
//           predefinedMetricType: ['predefinedMetricType'],
//         },
//         targetValue: ['targetValue'],
//       },
//       time: ['time'],
//       topicArn: ['topicArn'],
//       userData: ['userData'],
//       vPcZoneIdentifier: ['vPcZoneIdentifier'],
//     },
//     responseElements: {
//       alarms: [alarms],
//       failedScheduledActions: [failedScheduledActions],
//       failedScheduledUpdateGroupActions: [failedScheduledUpdateGroupActions],
//       policyArn: ['policyArn'],
//     },
//     sourceIpAddress: ['sourceIpAddress'],
//     userAgent: ['userAgent'],
//     userIdentity: {
//       accessKeyId: ['accessKeyId'],
//       accountId: ['accountId'],
//       arn: ['arn'],
//       principalId: ['principalId'],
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
	// errorCode property.
	//
	// Specify an array of string values to match this event if the actual value of errorCode is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorCode *[]*string `field:"optional" json:"errorCode" yaml:"errorCode"`
	// errorMessage property.
	//
	// Specify an array of string values to match this event if the actual value of errorMessage is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ErrorMessage *[]*string `field:"optional" json:"errorMessage" yaml:"errorMessage"`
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

