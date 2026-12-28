package previewawsautoscalingevents


// Type definition for RequestParameters.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as autoscaling_events } from '@aws-cdk/mixins-preview/aws-autoscaling';
//
//   declare const lifecycleHookSpecificationList: any;
//   declare const overrides: any;
//   declare const scheduledUpdateGroupActions: any;
//   const requestParameters: autoscaling_events.AWSAPICallViaCloudTrail.RequestParameters = {
//     adjustmentType: ['adjustmentType'],
//     autoScalingGroupName: ['autoScalingGroupName'],
//     availabilityZones: ['availabilityZones'],
//     breachThreshold: ['breachThreshold'],
//     defaultCooldown: ['defaultCooldown'],
//     desiredCapacity: ['desiredCapacity'],
//     forceDelete: ['forceDelete'],
//     granularity: ['granularity'],
//     healthCheckGracePeriod: ['healthCheckGracePeriod'],
//     healthCheckType: ['healthCheckType'],
//     honorCooldown: ['honorCooldown'],
//     imageId: ['imageId'],
//     instanceIds: ['instanceIds'],
//     instanceType: ['instanceType'],
//     launchConfigurationName: ['launchConfigurationName'],
//     launchTemplate: {
//       launchTemplateName: ['launchTemplateName'],
//     },
//     lifecycleHookSpecificationList: [lifecycleHookSpecificationList],
//     loadBalancerNames: ['loadBalancerNames'],
//     maxSize: ['maxSize'],
//     metrics: ['metrics'],
//     metricValue: ['metricValue'],
//     minSize: ['minSize'],
//     mixedInstancesPolicy: {
//       instancesDistribution: {
//         onDemandAllocationStrategy: ['onDemandAllocationStrategy'],
//         onDemandBaseCapacity: ['onDemandBaseCapacity'],
//         onDemandPercentageAboveBaseCapacity: ['onDemandPercentageAboveBaseCapacity'],
//         spotAllocationStrategy: ['spotAllocationStrategy'],
//         spotInstancePools: ['spotInstancePools'],
//       },
//       launchTemplate: {
//         launchTemplateSpecification: {
//           launchTemplateName: ['launchTemplateName'],
//           version: ['version'],
//         },
//         overrides: [overrides],
//       },
//     },
//     newInstancesProtectedFromScaleIn: ['newInstancesProtectedFromScaleIn'],
//     notificationTypes: ['notificationTypes'],
//     policyName: ['policyName'],
//     policyType: ['policyType'],
//     protectedFromScaleIn: ['protectedFromScaleIn'],
//     scalingAdjustment: ['scalingAdjustment'],
//     scheduledActionName: ['scheduledActionName'],
//     scheduledActionNames: ['scheduledActionNames'],
//     scheduledUpdateGroupActions: [scheduledUpdateGroupActions],
//     securityGroups: ['securityGroups'],
//     serviceLinkedRoleArn: ['serviceLinkedRoleArn'],
//     spotPrice: ['spotPrice'],
//     startTime: ['startTime'],
//     stepAdjustments: [{
//       metricIntervalLowerBound: ['metricIntervalLowerBound'],
//       scalingAdjustment: ['scalingAdjustment'],
//     }],
//     tags: [{
//       key: ['key'],
//       propagateAtLaunch: ['propagateAtLaunch'],
//       resourceId: ['resourceId'],
//       resourceType: ['resourceType'],
//       value: ['value'],
//     }],
//     targetGroupArns: ['targetGroupArns'],
//     targetTrackingConfiguration: {
//       customizedMetricSpecification: {
//         dimensions: [{
//           name: ['name'],
//           value: ['value'],
//         }],
//         metricName: ['metricName'],
//         namespace: ['namespace'],
//         statistic: ['statistic'],
//         unit: ['unit'],
//       },
//       predefinedMetricSpecification: {
//         predefinedMetricType: ['predefinedMetricType'],
//       },
//       targetValue: ['targetValue'],
//     },
//     time: ['time'],
//     topicArn: ['topicArn'],
//     userData: ['userData'],
//     vPcZoneIdentifier: ['vPcZoneIdentifier'],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_RequestParameters struct {
	// adjustmentType property.
	//
	// Specify an array of string values to match this event if the actual value of adjustmentType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AdjustmentType *[]*string `field:"optional" json:"adjustmentType" yaml:"adjustmentType"`
	// autoScalingGroupName property.
	//
	// Specify an array of string values to match this event if the actual value of autoScalingGroupName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AutoScalingGroupName *[]*string `field:"optional" json:"autoScalingGroupName" yaml:"autoScalingGroupName"`
	// availabilityZones property.
	//
	// Specify an array of string values to match this event if the actual value of availabilityZones is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	AvailabilityZones *[]*string `field:"optional" json:"availabilityZones" yaml:"availabilityZones"`
	// breachThreshold property.
	//
	// Specify an array of string values to match this event if the actual value of breachThreshold is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	BreachThreshold *[]*string `field:"optional" json:"breachThreshold" yaml:"breachThreshold"`
	// defaultCooldown property.
	//
	// Specify an array of string values to match this event if the actual value of defaultCooldown is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DefaultCooldown *[]*string `field:"optional" json:"defaultCooldown" yaml:"defaultCooldown"`
	// desiredCapacity property.
	//
	// Specify an array of string values to match this event if the actual value of desiredCapacity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	DesiredCapacity *[]*string `field:"optional" json:"desiredCapacity" yaml:"desiredCapacity"`
	// forceDelete property.
	//
	// Specify an array of string values to match this event if the actual value of forceDelete is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ForceDelete *[]*string `field:"optional" json:"forceDelete" yaml:"forceDelete"`
	// granularity property.
	//
	// Specify an array of string values to match this event if the actual value of granularity is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Granularity *[]*string `field:"optional" json:"granularity" yaml:"granularity"`
	// healthCheckGracePeriod property.
	//
	// Specify an array of string values to match this event if the actual value of healthCheckGracePeriod is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HealthCheckGracePeriod *[]*string `field:"optional" json:"healthCheckGracePeriod" yaml:"healthCheckGracePeriod"`
	// healthCheckType property.
	//
	// Specify an array of string values to match this event if the actual value of healthCheckType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HealthCheckType *[]*string `field:"optional" json:"healthCheckType" yaml:"healthCheckType"`
	// honorCooldown property.
	//
	// Specify an array of string values to match this event if the actual value of honorCooldown is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	HonorCooldown *[]*string `field:"optional" json:"honorCooldown" yaml:"honorCooldown"`
	// imageId property.
	//
	// Specify an array of string values to match this event if the actual value of imageId is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ImageId *[]*string `field:"optional" json:"imageId" yaml:"imageId"`
	// instanceIds property.
	//
	// Specify an array of string values to match this event if the actual value of instanceIds is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceIds *[]*string `field:"optional" json:"instanceIds" yaml:"instanceIds"`
	// instanceType property.
	//
	// Specify an array of string values to match this event if the actual value of instanceType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstanceType *[]*string `field:"optional" json:"instanceType" yaml:"instanceType"`
	// launchConfigurationName property.
	//
	// Specify an array of string values to match this event if the actual value of launchConfigurationName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchConfigurationName *[]*string `field:"optional" json:"launchConfigurationName" yaml:"launchConfigurationName"`
	// launchTemplate property.
	//
	// Specify an array of string values to match this event if the actual value of launchTemplate is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplate *AWSAPICallViaCloudTrail_LaunchTemplate `field:"optional" json:"launchTemplate" yaml:"launchTemplate"`
	// lifecycleHookSpecificationList property.
	//
	// Specify an array of string values to match this event if the actual value of lifecycleHookSpecificationList is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LifecycleHookSpecificationList *[]interface{} `field:"optional" json:"lifecycleHookSpecificationList" yaml:"lifecycleHookSpecificationList"`
	// loadBalancerNames property.
	//
	// Specify an array of string values to match this event if the actual value of loadBalancerNames is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LoadBalancerNames *[]*string `field:"optional" json:"loadBalancerNames" yaml:"loadBalancerNames"`
	// maxSize property.
	//
	// Specify an array of string values to match this event if the actual value of maxSize is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MaxSize *[]*string `field:"optional" json:"maxSize" yaml:"maxSize"`
	// metrics property.
	//
	// Specify an array of string values to match this event if the actual value of metrics is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Metrics *[]*string `field:"optional" json:"metrics" yaml:"metrics"`
	// metricValue property.
	//
	// Specify an array of string values to match this event if the actual value of metricValue is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MetricValue *[]*string `field:"optional" json:"metricValue" yaml:"metricValue"`
	// minSize property.
	//
	// Specify an array of string values to match this event if the actual value of minSize is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MinSize *[]*string `field:"optional" json:"minSize" yaml:"minSize"`
	// mixedInstancesPolicy property.
	//
	// Specify an array of string values to match this event if the actual value of mixedInstancesPolicy is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	MixedInstancesPolicy *AWSAPICallViaCloudTrail_MixedInstancesPolicy `field:"optional" json:"mixedInstancesPolicy" yaml:"mixedInstancesPolicy"`
	// newInstancesProtectedFromScaleIn property.
	//
	// Specify an array of string values to match this event if the actual value of newInstancesProtectedFromScaleIn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NewInstancesProtectedFromScaleIn *[]*string `field:"optional" json:"newInstancesProtectedFromScaleIn" yaml:"newInstancesProtectedFromScaleIn"`
	// notificationTypes property.
	//
	// Specify an array of string values to match this event if the actual value of notificationTypes is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	NotificationTypes *[]*string `field:"optional" json:"notificationTypes" yaml:"notificationTypes"`
	// policyName property.
	//
	// Specify an array of string values to match this event if the actual value of policyName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PolicyName *[]*string `field:"optional" json:"policyName" yaml:"policyName"`
	// policyType property.
	//
	// Specify an array of string values to match this event if the actual value of policyType is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	PolicyType *[]*string `field:"optional" json:"policyType" yaml:"policyType"`
	// protectedFromScaleIn property.
	//
	// Specify an array of string values to match this event if the actual value of protectedFromScaleIn is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ProtectedFromScaleIn *[]*string `field:"optional" json:"protectedFromScaleIn" yaml:"protectedFromScaleIn"`
	// scalingAdjustment property.
	//
	// Specify an array of string values to match this event if the actual value of scalingAdjustment is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScalingAdjustment *[]*string `field:"optional" json:"scalingAdjustment" yaml:"scalingAdjustment"`
	// scheduledActionName property.
	//
	// Specify an array of string values to match this event if the actual value of scheduledActionName is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScheduledActionName *[]*string `field:"optional" json:"scheduledActionName" yaml:"scheduledActionName"`
	// scheduledActionNames property.
	//
	// Specify an array of string values to match this event if the actual value of scheduledActionNames is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScheduledActionNames *[]*string `field:"optional" json:"scheduledActionNames" yaml:"scheduledActionNames"`
	// scheduledUpdateGroupActions property.
	//
	// Specify an array of string values to match this event if the actual value of scheduledUpdateGroupActions is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ScheduledUpdateGroupActions *[]interface{} `field:"optional" json:"scheduledUpdateGroupActions" yaml:"scheduledUpdateGroupActions"`
	// securityGroups property.
	//
	// Specify an array of string values to match this event if the actual value of securityGroups is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SecurityGroups *[]*string `field:"optional" json:"securityGroups" yaml:"securityGroups"`
	// serviceLinkedRoleARN property.
	//
	// Specify an array of string values to match this event if the actual value of serviceLinkedRoleARN is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ServiceLinkedRoleArn *[]*string `field:"optional" json:"serviceLinkedRoleArn" yaml:"serviceLinkedRoleArn"`
	// spotPrice property.
	//
	// Specify an array of string values to match this event if the actual value of spotPrice is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	SpotPrice *[]*string `field:"optional" json:"spotPrice" yaml:"spotPrice"`
	// startTime property.
	//
	// Specify an array of string values to match this event if the actual value of startTime is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StartTime *[]*string `field:"optional" json:"startTime" yaml:"startTime"`
	// stepAdjustments property.
	//
	// Specify an array of string values to match this event if the actual value of stepAdjustments is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	StepAdjustments *[]*AWSAPICallViaCloudTrail_RequestParametersItem1 `field:"optional" json:"stepAdjustments" yaml:"stepAdjustments"`
	// tags property.
	//
	// Specify an array of string values to match this event if the actual value of tags is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Tags *[]*AWSAPICallViaCloudTrail_RequestParametersItem `field:"optional" json:"tags" yaml:"tags"`
	// targetGroupARNs property.
	//
	// Specify an array of string values to match this event if the actual value of targetGroupARNs is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TargetGroupArns *[]*string `field:"optional" json:"targetGroupArns" yaml:"targetGroupArns"`
	// targetTrackingConfiguration property.
	//
	// Specify an array of string values to match this event if the actual value of targetTrackingConfiguration is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TargetTrackingConfiguration *AWSAPICallViaCloudTrail_TargetTrackingConfiguration `field:"optional" json:"targetTrackingConfiguration" yaml:"targetTrackingConfiguration"`
	// time property.
	//
	// Specify an array of string values to match this event if the actual value of time is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	Time *[]*string `field:"optional" json:"time" yaml:"time"`
	// topicARN property.
	//
	// Specify an array of string values to match this event if the actual value of topicARN is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	TopicArn *[]*string `field:"optional" json:"topicArn" yaml:"topicArn"`
	// userData property.
	//
	// Specify an array of string values to match this event if the actual value of userData is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	UserData *[]*string `field:"optional" json:"userData" yaml:"userData"`
	// vPCZoneIdentifier property.
	//
	// Specify an array of string values to match this event if the actual value of vPCZoneIdentifier is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	VPcZoneIdentifier *[]*string `field:"optional" json:"vPcZoneIdentifier" yaml:"vPcZoneIdentifier"`
}

