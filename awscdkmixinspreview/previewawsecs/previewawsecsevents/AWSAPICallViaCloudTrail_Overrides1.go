package previewawsecsevents


// Type definition for Overrides_1.
//
// Example:
//   // The code below shows an example of how to instantiate this type.
//   // The values are placeholders you should change.
//   import { events as ecs_events } from '@aws-cdk/mixins-preview/aws-ecs';
//
//   declare const environment: any;
//   declare const inferenceAcceleratorOverrides: any;
//   declare const resourceRequirements: any;
//   const overrides1: ecs_events.AWSAPICallViaCloudTrail.Overrides1 = {
//     containerOverrides: [{
//       command: ['command'],
//       cpu: ['cpu'],
//       environment: [environment],
//       memory: ['memory'],
//       name: ['name'],
//       resourceRequirements: [resourceRequirements],
//     }],
//     inferenceAcceleratorOverrides: [inferenceAcceleratorOverrides],
//   };
//
// Experimental.
type AWSAPICallViaCloudTrail_Overrides1 struct {
	// containerOverrides property.
	//
	// Specify an array of string values to match this event if the actual value of containerOverrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	ContainerOverrides *[]*AWSAPICallViaCloudTrail_Overrides1Item `field:"optional" json:"containerOverrides" yaml:"containerOverrides"`
	// inferenceAcceleratorOverrides property.
	//
	// Specify an array of string values to match this event if the actual value of inferenceAcceleratorOverrides is one of the values in the array. Use one of the constructors on the `aws_events.Match`  for more advanced matching options.
	// Default: - Do not filter on this field.
	//
	// Experimental.
	InferenceAcceleratorOverrides *[]interface{} `field:"optional" json:"inferenceAcceleratorOverrides" yaml:"inferenceAcceleratorOverrides"`
}

