package previewawsautoscalingevents


// Type definition for MixedInstancesPolicy.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as autoscaling_events } from '@aws-cdk/mixins-preview/aws-autoscaling';
//
//   declare const overrides: any;
//   const mixedInstancesPolicy: autoscaling_events.AWSAPICallViaCloudTrail.MixedInstancesPolicy = {
//     instancesDistribution: {
//       onDemandAllocationStrategy: ['onDemandAllocationStrategy'],
//       onDemandBaseCapacity: ['onDemandBaseCapacity'],
//       onDemandPercentageAboveBaseCapacity: ['onDemandPercentageAboveBaseCapacity'],
//       spotAllocationStrategy: ['spotAllocationStrategy'],
//       spotInstancePools: ['spotInstancePools'],
//     },
//     launchTemplate: {
//       launchTemplateSpecification: {
//         launchTemplateName: ['launchTemplateName'],
//         version: ['version'],
//       },
//       overrides: [overrides],
//     },
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_MixedInstancesPolicy struct {
	// instancesDistribution property.
	//
	// Specify an array of string values to match this event if the actual value of instancesDistribution is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InstancesDistribution *AWSAPICallViaCloudTrail_InstancesDistribution `field:"optional" json:"instancesDistribution" yaml:"instancesDistribution"`
	// launchTemplate property.
	//
	// Specify an array of string values to match this event if the actual value of launchTemplate is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	LaunchTemplate *AWSAPICallViaCloudTrail_LaunchTemplate1 `field:"optional" json:"launchTemplate" yaml:"launchTemplate"`
}

